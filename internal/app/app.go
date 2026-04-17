package app

import (
	"context"
	"fmt"
	"net"

	gosmtp "github.com/emersion/go-smtp"

	"smtpRouterToMysubmail/internal/config"
	"smtpRouterToMysubmail/internal/mysubmail"
	"smtpRouterToMysubmail/internal/smtpserver"
)

type Application struct {
	Server   *gosmtp.Server
	listener net.Listener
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
	server.AllowInsecureAuth = false

	return &Application{Server: server}, nil
}

func (a *Application) Listen() error {
	listener, err := net.Listen("tcp", a.Server.Addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", a.Server.Addr, err)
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
