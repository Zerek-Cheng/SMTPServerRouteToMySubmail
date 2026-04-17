package tests

import (
	"context"
	"strings"
	"testing"

	"smtpRouterToMysubmail/internal/mysubmail"
	"smtpRouterToMysubmail/internal/smtpserver"
)

type spySender struct {
	requests []mysubmail.SendRequest
}

func (s *spySender) Send(_ context.Context, req mysubmail.SendRequest) error {
	s.requests = append(s.requests, req)
	return nil
}

func TestSessionDataParsesAndForwardsMessage(t *testing.T) {
	spy := &spySender{}
	backend := smtpserver.NewBackend(spy)
	session, err := backend.NewSession(nil)
	if err != nil {
		t.Fatalf("NewSession returned error: %v", err)
	}

	if err := session.Mail("mailfrom@example.com", nil); err != nil {
		t.Fatalf("Mail returned error: %v", err)
	}
	if err := session.Rcpt("rcpt@example.com", nil); err != nil {
		t.Fatalf("Rcpt returned error: %v", err)
	}

	raw := strings.Join([]string{
		"Subject: demo",
		"Content-Type: text/plain; charset=utf-8",
		"",
		"body",
	}, "\r\n")

	if err := session.Data(strings.NewReader(raw)); err != nil {
		t.Fatalf("Data returned error: %v", err)
	}
	if len(spy.requests) != 1 {
		t.Fatalf("unexpected request count: %d", len(spy.requests))
	}
	if spy.requests[0].EnvelopeFrom != "mailfrom@example.com" {
		t.Fatalf("unexpected envelope from: %s", spy.requests[0].EnvelopeFrom)
	}
	if len(spy.requests[0].Recipients) != 1 || spy.requests[0].Recipients[0] != "rcpt@example.com" {
		t.Fatalf("unexpected recipients: %v", spy.requests[0].Recipients)
	}
	if spy.requests[0].Message.Subject != "demo" {
		t.Fatalf("unexpected subject: %s", spy.requests[0].Message.Subject)
	}
	if strings.TrimSpace(spy.requests[0].Message.TextBody) != "body" {
		t.Fatalf("unexpected text body: %q", spy.requests[0].Message.TextBody)
	}
}
