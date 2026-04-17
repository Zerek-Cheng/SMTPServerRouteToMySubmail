package app

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"

	gosmtp "github.com/emersion/go-smtp"

	"smtpRouterToMysubmail/internal/config"
	"smtpRouterToMysubmail/internal/mysubmail"
	"smtpRouterToMysubmail/internal/smtpserver"
)

type Application struct {
	Server      *gosmtp.Server
	listener    net.Listener
	implicitTLS bool
}

func New(cfg config.Config) (*Application, error) {
	client := mysubmail.New(mysubmail.ConfigFromApp(cfg))
	server := gosmtp.NewServer(smtpserver.NewBackend(client))
	server.Addr = cfg.Server.Listen
	server.Domain = cfg.Server.Hostname
	server.ReadTimeout = cfg.Server.ReadTimeout
	server.WriteTimeout = cfg.Server.WriteTimeout
	server.MaxMessageBytes = cfg.Server.MaxMessageBytes
	server.MaxRecipients = cfg.Server.MaxRecipients
	server.AllowInsecureAuth = true
	if cfg.Server.EnableSTARTTLS || cfg.Server.EnableTLS {
		tlsConfig, err := buildServerTLSConfig(cfg.Server.Listen, cfg.Server.Hostname)
		if err != nil {
			return nil, err
		}
		server.TLSConfig = tlsConfig
	}

	return &Application{
		Server:      server,
		implicitTLS: cfg.Server.EnableTLS,
	}, nil
}

func (a *Application) Listen() error {
	listener, err := net.Listen("tcp", a.Server.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", a.Server.Addr, err)
	}
	if a.implicitTLS {
		if a.Server.TLSConfig == nil {
			return fmt.Errorf("tls is enabled but server tls config is nil")
		}
		listener = tls.NewListener(listener, a.Server.TLSConfig)
	}
	a.listener = listener
	return nil
}

func (a *Application) Listener() net.Listener {
	return a.listener
}

func (a *Application) Shutdown(_ context.Context) error {
	if a.Server == nil {
		return nil
	}
	return a.Server.Close()
}
