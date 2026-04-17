package tests

import (
	"testing"

	"smtpRouterToMysubmail/internal/app"
	"smtpRouterToMysubmail/internal/config"
)

func TestNewApplicationCreatesServer(t *testing.T) {
	cfg := config.Config{
		Server: config.ServerConfig{
			Listen:   "127.0.0.1:6666",
			Hostname: "localhost",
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
}
