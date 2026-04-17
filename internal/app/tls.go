package app

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type caMaterial struct {
	certificate    *x509.Certificate
	privateKey     *rsa.PrivateKey
	certificatePEM []byte
	privateKeyPEM  []byte
}

func buildServerTLSConfig(listenAddr, hostname string) (*tls.Config, error) {
	certDir, err := ensureCertificateDir()
	if err != nil {
		return nil, err
	}

	ca, err := loadOrCreateCA(certDir)
	if err != nil {
		return nil, err
	}

	certPath := filepath.Join(certDir, "server.crt")
	keyPath := filepath.Join(certDir, "server.key")
	if cert, err := tls.LoadX509KeyPair(certPath, keyPath); err == nil {
		return buildTLSConfigFromCertificate(cert), nil
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("load existing server certificate: %w", err)
	}

	serverCertPEM, serverKeyPEM, err := createServerCertificate(listenAddr, hostname, ca)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(certPath, serverCertPEM, 0o644); err != nil {
		return nil, fmt.Errorf("write server certificate: %w", err)
	}
	if err := os.WriteFile(keyPath, serverKeyPEM, 0o600); err != nil {
		return nil, fmt.Errorf("write server private key: %w", err)
	}

	cert, err := tls.X509KeyPair(serverCertPEM, serverKeyPEM)
	if err != nil {
		return nil, fmt.Errorf("build server key pair: %w", err)
	}
	return buildTLSConfigFromCertificate(cert), nil
}

func loadOrCreateCA(certDir string) (caMaterial, error) {
	caCertPath := filepath.Join(certDir, "ca.crt")
	caKeyPath := filepath.Join(certDir, "ca.key")

	certPEM, certErr := os.ReadFile(caCertPath)
	keyPEM, keyErr := os.ReadFile(caKeyPath)
	if certErr == nil && keyErr == nil {
		certificate, privateKey, err := parseCA(certPEM, keyPEM)
		if err != nil {
			return caMaterial{}, fmt.Errorf("parse existing CA: %w", err)
		}
		return caMaterial{
			certificate:    certificate,
			privateKey:     privateKey,
			certificatePEM: certPEM,
			privateKeyPEM:  keyPEM,
		}, nil
	}
	if certErr != nil && !os.IsNotExist(certErr) {
		return caMaterial{}, fmt.Errorf("read CA certificate: %w", certErr)
	}
	if keyErr != nil && !os.IsNotExist(keyErr) {
		return caMaterial{}, fmt.Errorf("read CA key: %w", keyErr)
	}

	material, err := createCA()
	if err != nil {
		return caMaterial{}, err
	}
	if err := os.WriteFile(caCertPath, material.certificatePEM, 0o644); err != nil {
		return caMaterial{}, fmt.Errorf("write CA certificate: %w", err)
	}
	if err := os.WriteFile(caKeyPath, material.privateKeyPEM, 0o600); err != nil {
		return caMaterial{}, fmt.Errorf("write CA key: %w", err)
	}
	return material, nil
}

func createCA() (caMaterial, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return caMaterial{}, fmt.Errorf("generate CA private key: %w", err)
	}
	serialNumber, err := randomSerialNumber()
	if err != nil {
		return caMaterial{}, err
	}

	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   "smtpRouterToMysubmail Local CA",
			Organization: []string{"smtpRouterToMysubmail"},
		},
		NotBefore:             time.Now().Add(-1 * time.Hour),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, template, template, &privateKey.PublicKey, privateKey)
	if err != nil {
		return caMaterial{}, fmt.Errorf("create CA certificate: %w", err)
	}
	certificate, err := x509.ParseCertificate(derBytes)
	if err != nil {
		return caMaterial{}, fmt.Errorf("parse generated CA certificate: %w", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)})
	return caMaterial{
		certificate:    certificate,
		privateKey:     privateKey,
		certificatePEM: certPEM,
		privateKeyPEM:  keyPEM,
	}, nil
}

func parseCA(certPEM, keyPEM []byte) (*x509.Certificate, *rsa.PrivateKey, error) {
	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil {
		return nil, nil, fmt.Errorf("decode CA certificate PEM")
	}
	certificate, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("parse CA certificate: %w", err)
	}

	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		return nil, nil, fmt.Errorf("decode CA key PEM")
	}
	privateKey, err := x509.ParsePKCS1PrivateKey(keyBlock.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("parse CA private key: %w", err)
	}
	return certificate, privateKey, nil
}

func createServerCertificate(listenAddr, hostname string, ca caMaterial) ([]byte, []byte, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, nil, fmt.Errorf("generate server private key: %w", err)
	}
	serialNumber, err := randomSerialNumber()
	if err != nil {
		return nil, nil, err
	}

	sanHosts := collectCertificateHosts(listenAddr, hostname)
	commonName := sanHosts[0]
	dnsNames := make([]string, 0, len(sanHosts))
	ipAddresses := make([]net.IP, 0, len(sanHosts))
	for _, host := range sanHosts {
		if ip := net.ParseIP(host); ip != nil {
			ipAddresses = append(ipAddresses, ip)
			continue
		}
		dnsNames = append(dnsNames, host)
	}

	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName: commonName,
		},
		NotBefore:             time.Now().Add(-1 * time.Hour),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		DNSNames:              dnsNames,
		IPAddresses:           ipAddresses,
	}

	derBytes, err := x509.CreateCertificate(rand.Reader, template, ca.certificate, &privateKey.PublicKey, ca.privateKey)
	if err != nil {
		return nil, nil, fmt.Errorf("create server certificate: %w", err)
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: derBytes})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(privateKey)})
	return certPEM, keyPEM, nil
}

func randomSerialNumber() (*big.Int, error) {
	serialNumberLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serialNumber, err := rand.Int(rand.Reader, serialNumberLimit)
	if err != nil {
		return nil, fmt.Errorf("generate serial number: %w", err)
	}
	return serialNumber, nil
}

func ensureCertificateDir() (string, error) {
	workingDir, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}
	certDir := filepath.Join(workingDir, "cert")
	if err := os.MkdirAll(certDir, 0o755); err != nil {
		return "", fmt.Errorf("create certificate directory: %w", err)
	}
	return certDir, nil
}

func buildTLSConfigFromCertificate(cert tls.Certificate) *tls.Config {
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}
}

func collectCertificateHosts(listenAddr, hostname string) []string {
	hosts := make([]string, 0, 4)
	appendHost := func(value string) {
		value = strings.TrimSpace(value)
		if value == "" {
			return
		}
		if host, _, err := net.SplitHostPort(value); err == nil {
			value = host
		}
		if value == "" || value == "0.0.0.0" || value == "::" || value == "[::]" {
			return
		}
		for _, existing := range hosts {
			if strings.EqualFold(existing, value) {
				return
			}
		}
		hosts = append(hosts, value)
	}

	appendHost(listenAddr)
	appendHost(hostname)
	appendHost("localhost")
	if len(hosts) == 0 {
		hosts = append(hosts, "localhost")
	}
	return hosts
}
