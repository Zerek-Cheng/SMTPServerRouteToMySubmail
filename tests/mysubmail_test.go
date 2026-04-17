package tests

import (
	"context"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"smtpRouterToMysubmail/internal/message"
	"smtpRouterToMysubmail/internal/mysubmail"
)

func TestClientSendUsesSMTPRecipientsAndAttachments(t *testing.T) {
	var fields map[string]string
	var attachmentNames []string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/mail/send.json" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}

		mediaType, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil {
			t.Fatalf("parse content type: %v", err)
		}
		if mediaType != "multipart/form-data" {
			t.Fatalf("unexpected content type: %s", mediaType)
		}

		reader := multipart.NewReader(r.Body, params["boundary"])
		fields = map[string]string{}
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
			if part.FileName() != "" {
				attachmentNames = append(attachmentNames, part.FileName())
				continue
			}
			fields[part.FormName()] = string(data)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success"}`))
	}))
	defer server.Close()

	client := mysubmail.New(mysubmail.Config{
		APIBase:  server.URL,
		AppID:    "app-id",
		AppKey:   "app-key",
		From:     "sender@example.com",
		FromName: "Router",
	})

	err := client.Send(context.Background(), mysubmail.SendRequest{
		EnvelopeFrom: "bounce@example.com",
		Recipients:   []string{"a@example.com", "b@example.com"},
		Message: message.ParsedMessage{
			Subject:  "hello",
			TextBody: "plain",
			HTMLBody: "<p>plain</p>",
			ReplyTo:  "reply@example.com",
			Attachments: []message.Attachment{{
				Filename:    "test.txt",
				ContentType: "text/plain",
				Data:        []byte("hello"),
			}},
		},
	})
	if err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	if fields["appid"] != "app-id" {
		t.Fatalf("unexpected appid: %s", fields["appid"])
	}
	if fields["signature"] != "app-key" {
		t.Fatalf("unexpected signature: %s", fields["signature"])
	}
	if fields["to"] != "a@example.com,b@example.com" {
		t.Fatalf("unexpected recipients: %s", fields["to"])
	}
	if fields["from"] != "sender@example.com" {
		t.Fatalf("unexpected from: %s", fields["from"])
	}
	if fields["from_name"] != "Router" {
		t.Fatalf("unexpected from_name: %s", fields["from_name"])
	}
	if fields["subject"] != "hello" {
		t.Fatalf("unexpected subject: %s", fields["subject"])
	}
	if fields["text"] != "plain" {
		t.Fatalf("unexpected text body: %s", fields["text"])
	}
	if fields["html"] != "<p>plain</p>" {
		t.Fatalf("unexpected html body: %s", fields["html"])
	}
	if fields["reply"] != "reply@example.com" {
		t.Fatalf("unexpected reply: %s", fields["reply"])
	}
	if len(attachmentNames) != 1 || !strings.EqualFold(attachmentNames[0], "test.txt") {
		t.Fatalf("unexpected attachments: %v", attachmentNames)
	}
}

func TestClientSendAcceptsNumericResponseCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"success","code":0}`))
	}))
	defer server.Close()

	client := mysubmail.New(mysubmail.Config{
		APIBase:  server.URL,
		AppID:    "app-id",
		AppKey:   "app-key",
		From:     "sender@example.com",
		FromName: "Router",
	})

	err := client.Send(context.Background(), mysubmail.SendRequest{
		Recipients: []string{"a@example.com"},
		Message: message.ParsedMessage{
			Subject:  "hello",
			TextBody: "plain",
		},
	})
	if err != nil {
		t.Fatalf("Send returned error for numeric code response: %v", err)
	}
}
