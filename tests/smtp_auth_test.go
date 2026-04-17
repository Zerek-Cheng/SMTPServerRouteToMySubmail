package tests

import (
	"bytes"
	"testing"

	"github.com/emersion/go-sasl"

	"smtpRouterToMysubmail/internal/mysubmail"
	"smtpRouterToMysubmail/internal/smtpserver"
)

func TestSessionAuthMechanismsIncludesPlainAndLogin(t *testing.T) {
	backend := smtpserver.NewBackend(&spySender{})
	session, err := backend.NewSession(nil)
	if err != nil {
		t.Fatalf("NewSession returned error: %v", err)
	}

	authSession, ok := session.(interface {
		AuthMechanisms() []string
	})
	if !ok {
		t.Fatal("session does not implement AuthMechanisms")
	}

	mechanisms := authSession.AuthMechanisms()
	if len(mechanisms) != 2 {
		t.Fatalf("unexpected mechanism count: %d", len(mechanisms))
	}
	if mechanisms[0] != sasl.Login || mechanisms[1] != sasl.Plain {
		t.Fatalf("unexpected mechanisms: %v", mechanisms)
	}
}

func TestAuthPlainAcceptsAnyCredentials(t *testing.T) {
	backend := smtpserver.NewBackend(&spySender{})
	session, err := backend.NewSession(nil)
	if err != nil {
		t.Fatalf("NewSession returned error: %v", err)
	}

	authSession, ok := session.(interface {
		Auth(string) (sasl.Server, error)
	})
	if !ok {
		t.Fatal("session does not implement Auth")
	}

	server, err := authSession.Auth(sasl.Plain)
	if err != nil {
		t.Fatalf("Auth returned error: %v", err)
	}

	_, done, err := server.Next([]byte("\x00demo-user\x00any-password"))
	if err != nil {
		t.Fatalf("plain auth returned error: %v", err)
	}
	if !done {
		t.Fatal("plain auth did not finish")
	}
}

func TestAuthLoginAcceptsAnyCredentials(t *testing.T) {
	backend := smtpserver.NewBackend(&spySender{})
	session, err := backend.NewSession(nil)
	if err != nil {
		t.Fatalf("NewSession returned error: %v", err)
	}

	authSession, ok := session.(interface {
		Auth(string) (sasl.Server, error)
	})
	if !ok {
		t.Fatal("session does not implement Auth")
	}

	server, err := authSession.Auth(sasl.Login)
	if err != nil {
		t.Fatalf("Auth returned error: %v", err)
	}

	challenge, done, err := server.Next([]byte("demo-user"))
	if err != nil {
		t.Fatalf("login auth first step returned error: %v", err)
	}
	if done {
		t.Fatal("login auth finished too early")
	}
	if !bytes.Equal(challenge, []byte("Password:")) {
		t.Fatalf("unexpected login challenge: %q", string(challenge))
	}

	_, done, err = server.Next([]byte("any-password"))
	if err != nil {
		t.Fatalf("login auth second step returned error: %v", err)
	}
	if !done {
		t.Fatal("login auth did not finish")
	}
}

var _ = mysubmail.SendRequest{}
