package tests

import (
	"crypto/x509"
	"os"
	"path/filepath"
	"testing"

	"smtpRouterToMysubmail/internal/app"
	"smtpRouterToMysubmail/internal/config"
)

func TestNewApplicationCreatesServer(t *testing.T) {
	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:         "127.0.0.1:6666",
			Hostname:       "localhost",
			EnableSTARTTLS: true,
			EnableTLS:      false,
		},
		MySubMail: config.MySubMailConfig{
			APIBase:  "http://127.0.0.1:18080",
			AppID:    "app-id",
			AppKey:   "app-key",
			From:     "sender@example.com",
			FromName: "Router",
		},
	}

	instance, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New returned error: %v", err)
	}
	if instance.Server == nil {
		t.Fatal("expected smtp server")
	}
	if !instance.Server.AllowInsecureAuth {
		t.Fatal("expected insecure auth to be enabled for plain smtp")
	}
	if instance.Server.TLSConfig == nil {
		t.Fatal("expected TLS config when starttls is enabled")
	}
}

func TestNewApplicationLeavesTLSDisabledWhenStartTLSIsOff(t *testing.T) {
	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:         "127.0.0.1:6666",
			Hostname:       "localhost",
			EnableSTARTTLS: false,
			EnableTLS:      false,
		},
		MySubMail: config.MySubMailConfig{
			APIBase:  "http://127.0.0.1:18080",
			AppID:    "app-id",
			AppKey:   "app-key",
			From:     "sender@example.com",
			FromName: "Router",
		},
	}

	instance, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New returned error: %v", err)
	}
	if instance.Server.TLSConfig != nil {
		t.Fatal("expected TLS config to stay nil when starttls is disabled")
	}
}

func TestNewApplicationCreatesTLSConfigWhenImplicitTLSIsEnabled(t *testing.T) {
	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:         "127.0.0.1:6666",
			Hostname:       "localhost",
			EnableSTARTTLS: false,
			EnableTLS:      true,
		},
		MySubMail: config.MySubMailConfig{
			APIBase:  "http://127.0.0.1:18080",
			AppID:    "app-id",
			AppKey:   "app-key",
			From:     "sender@example.com",
			FromName: "Router",
		},
	}

	instance, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New returned error: %v", err)
	}
	if instance.Server.TLSConfig == nil {
		t.Fatal("expected TLS config when enable_tls is enabled")
	}
}

func TestNewApplicationTLSCertificateUsesListenAddressForIPSAN(t *testing.T) {
	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:         "10.0.0.2:6666",
			Hostname:       "localhost",
			EnableSTARTTLS: false,
			EnableTLS:      true,
		},
		MySubMail: config.MySubMailConfig{
			APIBase:  "http://127.0.0.1:18080",
			AppID:    "app-id",
			AppKey:   "app-key",
			From:     "sender@example.com",
			FromName: "Router",
		},
	}

	instance, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New returned error: %v", err)
	}
	if instance.Server.TLSConfig == nil || len(instance.Server.TLSConfig.Certificates) == 0 {
		t.Fatal("expected TLS certificate to be generated")
	}

	certDER := instance.Server.TLSConfig.Certificates[0].Certificate[0]
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		t.Fatalf("parse certificate: %v", err)
	}
	if len(cert.IPAddresses) == 0 || cert.IPAddresses[0].String() != "10.0.0.2" {
		t.Fatalf("expected certificate IP SANs to include 10.0.0.2, got %v", cert.IPAddresses)
	}
}

func TestNewApplicationWritesCertificateFilesToCertDirectory(t *testing.T) {
	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(originalWD)
	}()

	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:         "127.0.0.1:6666",
			Hostname:       "localhost",
			EnableSTARTTLS: false,
			EnableTLS:      true,
		},
		MySubMail: config.MySubMailConfig{
			APIBase:  "http://127.0.0.1:18080",
			AppID:    "app-id",
			AppKey:   "app-key",
			From:     "sender@example.com",
			FromName: "Router",
		},
	}

	instance, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New returned error: %v", err)
	}
	if instance.Server.TLSConfig == nil {
		t.Fatal("expected TLS config when enable_tls is enabled")
	}

	certPath := filepath.Join(tempDir, "cert", "server.crt")
	keyPath := filepath.Join(tempDir, "cert", "server.key")
	caCertPath := filepath.Join(tempDir, "cert", "ca.crt")
	caKeyPath := filepath.Join(tempDir, "cert", "ca.key")
	if _, err := os.Stat(certPath); err != nil {
		t.Fatalf("expected certificate file to exist: %v", err)
	}
	if _, err := os.Stat(keyPath); err != nil {
		t.Fatalf("expected key file to exist: %v", err)
	}
	if _, err := os.Stat(caCertPath); err != nil {
		t.Fatalf("expected CA certificate file to exist: %v", err)
	}
	if _, err := os.Stat(caKeyPath); err != nil {
		t.Fatalf("expected CA key file to exist: %v", err)
	}
}

func TestNewApplicationReusesExistingCertificateFiles(t *testing.T) {
	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(originalWD)
	}()

	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:         "127.0.0.1:6666",
			Hostname:       "localhost",
			EnableSTARTTLS: false,
			EnableTLS:      true,
		},
		MySubMail: config.MySubMailConfig{
			APIBase:  "http://127.0.0.1:18080",
			AppID:    "app-id",
			AppKey:   "app-key",
			From:     "sender@example.com",
			FromName: "Router",
		},
	}

	if _, err := app.New(cfg); err != nil {
		t.Fatalf("first app.New returned error: %v", err)
	}

	certPath := filepath.Join(tempDir, "cert", "server.crt")
	keyPath := filepath.Join(tempDir, "cert", "server.key")
	caCertPath := filepath.Join(tempDir, "cert", "ca.crt")
	caKeyPath := filepath.Join(tempDir, "cert", "ca.key")
	certBefore, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatalf("read certificate before: %v", err)
	}
	keyBefore, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read key before: %v", err)
	}
	caCertBefore, err := os.ReadFile(caCertPath)
	if err != nil {
		t.Fatalf("read CA certificate before: %v", err)
	}
	caKeyBefore, err := os.ReadFile(caKeyPath)
	if err != nil {
		t.Fatalf("read CA key before: %v", err)
	}

	if _, err := app.New(cfg); err != nil {
		t.Fatalf("second app.New returned error: %v", err)
	}

	certAfter, err := os.ReadFile(certPath)
	if err != nil {
		t.Fatalf("read certificate after: %v", err)
	}
	keyAfter, err := os.ReadFile(keyPath)
	if err != nil {
		t.Fatalf("read key after: %v", err)
	}
	caCertAfter, err := os.ReadFile(caCertPath)
	if err != nil {
		t.Fatalf("read CA certificate after: %v", err)
	}
	caKeyAfter, err := os.ReadFile(caKeyPath)
	if err != nil {
		t.Fatalf("read CA key after: %v", err)
	}

	if string(certBefore) != string(certAfter) {
		t.Fatal("expected certificate file to be reused without regeneration")
	}
	if string(keyBefore) != string(keyAfter) {
		t.Fatal("expected key file to be reused without regeneration")
	}
	if string(caCertBefore) != string(caCertAfter) {
		t.Fatal("expected CA certificate file to be reused without regeneration")
	}
	if string(caKeyBefore) != string(caKeyAfter) {
		t.Fatal("expected CA key file to be reused without regeneration")
	}
}

func TestNewApplicationServerCertificateIsSignedByLocalCA(t *testing.T) {
	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("chdir temp dir: %v", err)
	}
	defer func() {
		_ = os.Chdir(originalWD)
	}()

	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:         "127.0.0.1:6666",
			Hostname:       "localhost",
			EnableSTARTTLS: false,
			EnableTLS:      true,
		},
		MySubMail: config.MySubMailConfig{
			APIBase:  "http://127.0.0.1:18080",
			AppID:    "app-id",
			AppKey:   "app-key",
			From:     "sender@example.com",
			FromName: "Router",
		},
	}

	instance, err := app.New(cfg)
	if err != nil {
		t.Fatalf("app.New returned error: %v", err)
	}
	if instance.Server.TLSConfig == nil || len(instance.Server.TLSConfig.Certificates) == 0 {
		t.Fatal("expected TLS certificate to be generated")
	}

	serverCertDER := instance.Server.TLSConfig.Certificates[0].Certificate[0]
	serverCert, err := x509.ParseCertificate(serverCertDER)
	if err != nil {
		t.Fatalf("parse server certificate: %v", err)
	}

	caPEM, err := os.ReadFile(filepath.Join(tempDir, "cert", "ca.crt"))
	if err != nil {
		t.Fatalf("read CA certificate: %v", err)
	}
	caPool := x509.NewCertPool()
	if !caPool.AppendCertsFromPEM(caPEM) {
		t.Fatal("append CA certificate to pool")
	}
	if _, err := serverCert.Verify(x509.VerifyOptions{Roots: caPool}); err != nil {
		t.Fatalf("expected server certificate to verify against local CA: %v", err)
	}
}
