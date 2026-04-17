package smtpserver

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/emersion/go-sasl"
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
	backend       *Backend
	mailFrom      string
	recipients    []string
	authenticated bool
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

func (s *Session) AuthMechanisms() []string {
	return []string{sasl.Login, sasl.Plain}
}

func (s *Session) Auth(mech string) (sasl.Server, error) {
	switch mech {
	case sasl.Plain:
		return sasl.NewPlainServer(func(_, _, _ string) error {
			s.authenticated = true
			return nil
		}), nil
	case sasl.Login:
		return &loginServer{
			onSuccess: func(_, _ string) {
				s.authenticated = true
			},
		}, nil
	default:
		return nil, errors.New("unsupported auth mechanism")
	}
}

type loginServer struct {
	username  string
	stage     int
	onSuccess func(username, password string)
}

func (s *loginServer) Next(response []byte) (challenge []byte, done bool, err error) {
	switch s.stage {
	case 0:
		s.username = string(response)
		s.stage = 1
		return []byte("Password:"), false, nil
	case 1:
		if s.onSuccess != nil {
			s.onSuccess(s.username, string(response))
		}
		s.stage = 2
		return nil, true, nil
	default:
		return nil, true, nil
	}
}

var _ gosmtp.Backend = (*Backend)(nil)
var _ gosmtp.Session = (*Session)(nil)
var _ gosmtp.AuthSession = (*Session)(nil)
var _ sasl.Server = (*loginServer)(nil)
var _ = message.Attachment{}
