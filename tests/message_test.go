package tests

import (
	"strings"
	"testing"

	"smtpRouterToMysubmail/internal/message"
)

func TestParseMessageMultipart(t *testing.T) {
	raw := strings.Join([]string{
		"From: sender@example.com",
		"To: first@example.com",
		"Reply-To: reply@example.com",
		"Subject: Test Subject",
		"MIME-Version: 1.0",
		"Content-Type: multipart/mixed; boundary=frontier",
		"",
		"--frontier",
		"Content-Type: multipart/alternative; boundary=alt",
		"",
		"--alt",
		"Content-Type: text/plain; charset=utf-8",
		"",
		"plain body",
		"--alt",
		"Content-Type: text/html; charset=utf-8",
		"",
		"<p>html body</p>",
		"--alt--",
		"--frontier",
		"Content-Type: text/plain",
		"Content-Disposition: attachment; filename=test.txt",
		"",
		"hello attachment",
		"--frontier--",
		"",
	}, "\r\n")

	msg, err := message.Parse([]byte(raw))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if msg.Subject != "Test Subject" {
		t.Fatalf("unexpected subject: %s", msg.Subject)
	}
	if strings.TrimSpace(msg.TextBody) != "plain body" {
		t.Fatalf("unexpected text body: %q", msg.TextBody)
	}
	if strings.TrimSpace(msg.HTMLBody) != "<p>html body</p>" {
		t.Fatalf("unexpected html body: %q", msg.HTMLBody)
	}
	if msg.ReplyTo != "reply@example.com" {
		t.Fatalf("unexpected reply-to: %s", msg.ReplyTo)
	}
	if len(msg.Attachments) != 1 {
		t.Fatalf("unexpected attachment count: %d", len(msg.Attachments))
	}
	if msg.Attachments[0].Filename != "test.txt" {
		t.Fatalf("unexpected attachment filename: %s", msg.Attachments[0].Filename)
	}
	if string(msg.Attachments[0].Data) != "hello attachment" {
		t.Fatalf("unexpected attachment body: %q", string(msg.Attachments[0].Data))
	}
}
