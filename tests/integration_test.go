package tests

import (
	"crypto/tls"
	"io"
	"mime"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"net/smtp"
	"strings"
	"testing"
	"time"

	gosmtp "github.com/emersion/go-smtp"

	"smtpRouterToMysubmail/internal/app"
	"smtpRouterToMysubmail/internal/config"
	"smtpRouterToMysubmail/internal/mysubmail"
	"smtpRouterToMysubmail/internal/smtpserver"
)

func TestSMTPToMySubMailMock(t *testing.T) {
	received := make(chan map[string]string, 1)
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			t.Fatalf("parse content type: %v", err)
		}
		if mediaType != "multipart/form-data" {
			t.Fatalf("unexpected media type: %s", mediaType)
		}

		reader := multipart.NewReader(r.Body, params["boundary"])
		fields := map[string]string{}
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("read multipart: %v", err)
			}
			data, err := io.ReadAll(part)
			if err != nil {
				t.Fatalf("read part: %v", err)
			}
			if part.FileName() == "" {
				fields[part.FormName()] = string(data)
			}
		}
		received <- fields
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	defer apiServer.Close()

	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:          "127.0.0.1:0",
			Hostname:        "localhost",
			ReadTimeout:     10 * time.Second,
			WriteTimeout:    10 * time.Second,
			MaxMessageBytes: 1024 * 1024,
			MaxRecipients:   10,
		},
		MySubMail: config.MySubMailConfig{
			APIBase:  apiServer.URL,
			AppID:    "app-id",
			AppKey:   "app-key",
			From:     "sender@example.com",
			FromName: "Router",
		},
	}

	client := mysubmail.New(mysubmail.ConfigFromApp(cfg))
	server := gosmtp.NewServer(smtpserver.NewBackend(client))
	server.Domain = cfg.Server.Hostname
	server.MaxMessageBytes = cfg.Server.MaxMessageBytes
	server.MaxRecipients = cfg.Server.MaxRecipients

	listener, err := net.Listen("tcp", cfg.Server.Listen)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.Serve(listener)
	}()
	defer func() {
		_ = server.Close()
		select {
		case err := <-serverErr:
			if err != nil && !strings.Contains(err.Error(), "closed") {
				t.Fatalf("server returned error: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timeout waiting for smtp server shutdown")
		}
	}()

	msg := strings.Join([]string{
		"From: app@example.com",
		"To: rcpt@example.com",
		"Subject: integration",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"",
		"integration body",
	}, "\r\n")
	if err := smtp.SendMail(listener.Addr().String(), nil, "mailfrom@example.com", []string{"rcpt@example.com"}, []byte(msg)); err != nil {
		t.Fatalf("SendMail returned error: %v", err)
	}

	select {
	case fields := <-received:
		if fields["to"] != "rcpt@example.com" {
			t.Fatalf("unexpected to: %s", fields["to"])
		}
		if fields["subject"] != "integration" {
			t.Fatalf("unexpected subject: %s", fields["subject"])
		}
		if strings.TrimSpace(fields["text"]) != "integration body" {
			t.Fatalf("unexpected text body: %q", fields["text"])
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for MySubMail request")
	}
}

func TestSMTPToMySubMailMockWithPlainAuth(t *testing.T) {
	received := make(chan map[string]string, 1)
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			t.Fatalf("parse content type: %v", err)
		}
		if mediaType != "multipart/form-data" {
			t.Fatalf("unexpected media type: %s", mediaType)
		}

		reader := multipart.NewReader(r.Body, params["boundary"])
		fields := map[string]string{}
		for {
			part, err := reader.NextPart()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("read multipart: %v", err)
			}
			data, err := io.ReadAll(part)
			if err != nil {
				t.Fatalf("read part: %v", err)
			}
			if part.FileName() == "" {
				fields[part.FormName()] = string(data)
			}
		}
		received <- fields
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	defer apiServer.Close()

	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:          "127.0.0.1:0",
			Hostname:        "localhost",
			ReadTimeout:     10 * time.Second,
			WriteTimeout:    10 * time.Second,
			MaxMessageBytes: 1024 * 1024,
			MaxRecipients:   10,
		},
		MySubMail: config.MySubMailConfig{
			APIBase:  apiServer.URL,
			AppID:    "app-id",
			AppKey:   "app-key",
			From:     "sender@example.com",
			FromName: "Router",
		},
	}

	client := mysubmail.New(mysubmail.ConfigFromApp(cfg))
	server := gosmtp.NewServer(smtpserver.NewBackend(client))
	server.Domain = cfg.Server.Hostname
	server.MaxMessageBytes = cfg.Server.MaxMessageBytes
	server.MaxRecipients = cfg.Server.MaxRecipients
	server.AllowInsecureAuth = true

	listener, err := net.Listen("tcp", cfg.Server.Listen)
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.Serve(listener)
	}()
	defer func() {
		_ = server.Close()
		select {
		case err := <-serverErr:
			if err != nil && !strings.Contains(err.Error(), "closed") {
				t.Fatalf("server returned error: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timeout waiting for smtp server shutdown")
		}
	}()

	msg := strings.Join([]string{
		"From: app@example.com",
		"To: rcpt@example.com",
		"Subject: integration-auth",
		"MIME-Version: 1.0",
		"Content-Type: text/plain; charset=utf-8",
		"",
		"auth body",
	}, "\r\n")
	auth := smtp.PlainAuth("", "random-user", "random-password", "127.0.0.1")
	if err := smtp.SendMail(listener.Addr().String(), auth, "mailfrom@example.com", []string{"rcpt@example.com"}, []byte(msg)); err != nil {
		t.Fatalf("SendMail returned error: %v", err)
	}

	select {
	case fields := <-received:
		if fields["to"] != "rcpt@example.com" {
			t.Fatalf("unexpected to: %s", fields["to"])
		}
		if fields["subject"] != "integration-auth" {
			t.Fatalf("unexpected subject: %s", fields["subject"])
		}
		if strings.TrimSpace(fields["text"]) != "auth body" {
			t.Fatalf("unexpected text body: %q", fields["text"])
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timeout waiting for MySubMail request")
	}
}

func TestStartTLSExtensionDependsOnConfig(t *testing.T) {
	enabled := config.Config{
		Server: config.ServerConfig{
			Listen:          "127.0.0.1:0",
			Hostname:        "localhost",
			EnableTLS:       false,
			EnableSTARTTLS:  true,
			ReadTimeout:     10 * time.Second,
			WriteTimeout:    10 * time.Second,
			MaxMessageBytes: 1024 * 1024,
			MaxRecipients:   10,
		},
		MySubMail: config.MySubMailConfig{
			APIBase:  "http://127.0.0.1:18080",
			AppID:    "app-id",
			AppKey:   "app-key",
			From:     "sender@example.com",
			FromName: "Router",
		},
	}

	enabledApp, err := app.New(enabled)
	if err != nil {
		t.Fatalf("app.New enabled returned error: %v", err)
	}
	if err := enabledApp.Listen(); err != nil {
		t.Fatalf("enabled app listen: %v", err)
	}
	defer enabledApp.Listener().Close()

	enabledErr := make(chan error, 1)
	go func() {
		enabledErr <- enabledApp.Server.Serve(enabledApp.Listener())
	}()
	defer func() {
		_ = enabledApp.Server.Close()
		select {
		case err := <-enabledErr:
			if err != nil && !strings.Contains(err.Error(), "closed") {
				t.Fatalf("enabled server returned error: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timeout waiting for enabled server shutdown")
		}
	}()

	clientEnabled, err := gosmtp.Dial(enabledApp.Listener().Addr().String())
	if err != nil {
		t.Fatalf("dial enabled server: %v", err)
	}
	defer clientEnabled.Close()
	if ok, _ := clientEnabled.Extension("STARTTLS"); !ok {
		t.Fatal("expected STARTTLS extension when enabled")
	}

	disabled := enabled
	disabled.Server.EnableSTARTTLS = false
	disabledApp, err := app.New(disabled)
	if err != nil {
		t.Fatalf("app.New disabled returned error: %v", err)
	}
	if err := disabledApp.Listen(); err != nil {
		t.Fatalf("disabled app listen: %v", err)
	}
	defer disabledApp.Listener().Close()

	disabledErr := make(chan error, 1)
	go func() {
		disabledErr <- disabledApp.Server.Serve(disabledApp.Listener())
	}()
	defer func() {
		_ = disabledApp.Server.Close()
		select {
		case err := <-disabledErr:
			if err != nil && !strings.Contains(err.Error(), "closed") {
				t.Fatalf("disabled server returned error: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timeout waiting for disabled server shutdown")
		}
	}()

	clientDisabled, err := gosmtp.Dial(disabledApp.Listener().Addr().String())
	if err != nil {
		t.Fatalf("dial disabled server: %v", err)
	}
	defer clientDisabled.Close()
	if ok, _ := clientDisabled.Extension("STARTTLS"); ok {
		t.Fatal("expected STARTTLS extension to be absent when disabled")
	}
}

func TestImplicitTLSEnabledByConfig(t *testing.T) {
	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:          "127.0.0.1:0",
			Hostname:        "localhost",
			EnableTLS:       true,
			EnableSTARTTLS:  true,
			ReadTimeout:     10 * time.Second,
			WriteTimeout:    10 * time.Second,
			MaxMessageBytes: 1024 * 1024,
			MaxRecipients:   10,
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
	if err := instance.Listen(); err != nil {
		t.Fatalf("instance.Listen returned error: %v", err)
	}
	defer instance.Listener().Close()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- instance.Server.Serve(instance.Listener())
	}()
	defer func() {
		_ = instance.Server.Close()
		select {
		case err := <-serverErr:
			if err != nil && !strings.Contains(err.Error(), "closed") {
				t.Fatalf("implicit tls server returned error: %v", err)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("timeout waiting for implicit tls server shutdown")
		}
	}()

	conn, err := tls.Dial("tcp", instance.Listener().Addr().String(), &tls.Config{
		InsecureSkipVerify: true,
		ServerName:         "localhost",
	})
	if err != nil {
		t.Fatalf("tls.Dial returned error: %v", err)
	}
	defer conn.Close()

	client := gosmtp.NewClient(conn)
	defer client.Close()
	if ok, _ := client.Extension("STARTTLS"); ok {
		t.Fatal("expected STARTTLS extension to be absent on implicit TLS listener")
	}
}
