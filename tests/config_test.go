package tests

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"smtpRouterToMysubmail/internal/config"
)

func TestLoadConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	content := []byte(`
server:
  listen: "127.0.0.1:6666"
  hostname: "localhost"
  enable_tls: false
  enable_starttls: true
  read_timeout: 30s
  write_timeout: 45s
  max_message_bytes: 1048576
  max_recipients: 10
mysubmail:
  api_base: "http://127.0.0.1:18080"
  appid: "app-id"
  appkey: "app-key"
  use_md5_signature: false
  from: "sender@example.com"
  from_name: "Router"
logging:
  level: "info"
`)
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Server.Listen != "127.0.0.1:6666" {
		t.Fatalf("unexpected listen address: %s", cfg.Server.Listen)
	}
	if !cfg.Server.EnableSTARTTLS {
		t.Fatal("expected enable_starttls to be true")
	}
	if cfg.Server.EnableTLS {
		t.Fatal("expected enable_tls to default to false in test fixture")
	}
	if cfg.Server.ReadTimeout != 30*time.Second {
		t.Fatalf("unexpected read timeout: %v", cfg.Server.ReadTimeout)
	}
	if cfg.Server.WriteTimeout != 45*time.Second {
		t.Fatalf("unexpected write timeout: %v", cfg.Server.WriteTimeout)
	}
	if cfg.MySubMail.From != "sender@example.com" {
		t.Fatalf("unexpected from address: %s", cfg.MySubMail.From)
	}
}

func TestLoadConfigAppliesLocalOverride(t *testing.T) {
	dir := t.TempDir()
	basePath := filepath.Join(dir, "config.yml")
	localPath := filepath.Join(dir, "config.local.yml")

	baseContent := []byte(`
server:
  listen: "127.0.0.1:6666"
  hostname: "localhost"
  enable_tls: false
  enable_starttls: false
  read_timeout: 30s
  write_timeout: 45s
  max_message_bytes: 1048576
  max_recipients: 10
mysubmail:
  api_base: "https://api-v4.mysubmail.com"
  appid: "app-id"
  appkey: "base-key"
  use_md5_signature: false
  from: "sender@example.com"
  from_name: "Router"
logging:
  level: "info"
`)
	localContent := []byte(`
server:
  listen: "127.0.0.1:7777"
  enable_tls: true
  enable_starttls: true
mysubmail:
  appkey: "local-key"
`)

	if err := os.WriteFile(basePath, baseContent, 0o644); err != nil {
		t.Fatalf("write base config: %v", err)
	}
	if err := os.WriteFile(localPath, localContent, 0o644); err != nil {
		t.Fatalf("write local config: %v", err)
	}

	cfg, err := config.Load(basePath)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if cfg.Server.Listen != "127.0.0.1:7777" {
		t.Fatalf("unexpected overridden listen address: %s", cfg.Server.Listen)
	}
	if !cfg.Server.EnableSTARTTLS {
		t.Fatal("expected overridden enable_starttls to be true")
	}
	if !cfg.Server.EnableTLS {
		t.Fatal("expected overridden enable_tls to be true")
	}
	if cfg.MySubMail.AppKey != "local-key" {
		t.Fatalf("unexpected overridden appkey: %s", cfg.MySubMail.AppKey)
	}
	if cfg.MySubMail.From != "sender@example.com" {
		t.Fatalf("unexpected preserved from address: %s", cfg.MySubMail.From)
	}
}
