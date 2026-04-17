package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Server    ServerConfig    `yaml:"server"`
	MySubMail MySubMailConfig `yaml:"mysubmail"`
	Logging   LoggingConfig   `yaml:"logging"`
}

type ServerConfig struct {
	Listen          string        `yaml:"listen"`
	Hostname        string        `yaml:"hostname"`
	EnableTLS       bool          `yaml:"enable_tls"`
	EnableSTARTTLS  bool          `yaml:"enable_starttls"`
	ReadTimeout     time.Duration `yaml:"read_timeout"`
	WriteTimeout    time.Duration `yaml:"write_timeout"`
	MaxMessageBytes int64         `yaml:"max_message_bytes"`
	MaxRecipients   int           `yaml:"max_recipients"`
}

type MySubMailConfig struct {
	APIBase         string `yaml:"api_base"`
	AppID           string `yaml:"appid"`
	AppKey          string `yaml:"appkey"`
	UseMD5Signature bool   `yaml:"use_md5_signature"`
	From            string `yaml:"from"`
	FromName        string `yaml:"from_name"`
}

type LoggingConfig struct {
	Level string `yaml:"level"`
}

func Load(path string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	localPath := filepath.Join(filepath.Dir(path), "config.local.yml")
	if localData, err := os.ReadFile(localPath); err == nil {
		if err := yaml.Unmarshal(localData, &cfg); err != nil {
			return Config{}, fmt.Errorf("parse local config: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("read local config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Server.Listen == "" {
		return errors.New("server.listen is required")
	}
	if c.Server.Hostname == "" {
		return errors.New("server.hostname is required")
	}
	if c.Server.ReadTimeout <= 0 {
		c.Server.ReadTimeout = 30 * time.Second
	}
	if c.Server.WriteTimeout <= 0 {
		c.Server.WriteTimeout = 30 * time.Second
	}
	if c.Server.MaxMessageBytes <= 0 {
		return errors.New("server.max_message_bytes must be greater than 0")
	}
	if c.Server.MaxRecipients <= 0 {
		return errors.New("server.max_recipients must be greater than 0")
	}
	if c.MySubMail.APIBase == "" {
		return errors.New("mysubmail.api_base is required")
	}
	if c.MySubMail.AppID == "" {
		return errors.New("mysubmail.appid is required")
	}
	if c.MySubMail.AppKey == "" {
		return errors.New("mysubmail.appkey is required")
	}
	if c.MySubMail.From == "" {
		return errors.New("mysubmail.from is required")
	}
	if c.MySubMail.FromName == "" {
		return errors.New("mysubmail.from_name is required")
	}
	return nil
}
