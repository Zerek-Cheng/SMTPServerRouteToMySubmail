package smtpserver

import (
	"context"
	"fmt"
	"io"

	gosmtp "github.com/emersion/go-smtp"

	"smtpRouterToMysubmail/internal/message"
	"smtpRouterToMysubmail/internal/mysubmail"
)

type Sender interface {
	Send(ctx context.Context, req mysubmail.SendRequest) error
}

type Backend struct {
	sender Sender
}

type Session struct {
	backend    *Backend
	mailFrom   string
	recipients []string
}

func NewBackend(sender Sender) *Backend {
	return &Backend{sender: sender}
}

func (b *Backend) NewSession(_ *gosmtp.Conn) (gosmtp.Session, error) {
	return &Session{backend: b}, nil
}

func (s *Session) Reset() {
	s.mailFrom = ""
	s.recipients = nil
}

func (s *Session) Logout() error {
	s.Reset()
	return nil
}

func (s *Session) Mail(from string, _ *gosmtp.MailOptions) error {
	s.mailFrom = from
	s.recipients = nil
	return nil
}

func (s *Session) Rcpt(to string, _ *gosmtp.RcptOptions) error {
	s.recipients = append(s.recipients, to)
	return nil
}

func (s *Session) Data(r io.Reader) error {
	raw, err := io.ReadAll(r)
	if err != nil {
		return fmt.Errorf("read message data: %w", err)
	}

	parsed, err := message.Parse(raw)
	if err != nil {
		return fmt.Errorf("parse message: %w", err)
	}

	if err := s.backend.sender.Send(context.Background(), mysubmail.SendRequest{
		EnvelopeFrom: s.mailFrom,
		Recipients:   append([]string(nil), s.recipients...),
		Message:      parsed,
	}); err != nil {
		return fmt.Errorf("forward message: %w", err)
	}

	s.Reset()
	return nil
}

var _ gosmtp.Backend = (*Backend)(nil)
var _ gosmtp.Session = (*Session)(nil)
var _ = message.Attachment{}
