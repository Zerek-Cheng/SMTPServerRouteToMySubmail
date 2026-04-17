package tests

import (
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
