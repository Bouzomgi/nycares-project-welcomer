package main

import (
	"context"
	"errors"
	"net/http"
	"testing"

	spm "github.com/Bouzomgi/nycares-project-welcomer/internal/app/sendandpinmessage"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/domain"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/models"
)

type fakeMessenger struct {
	sendErr, pinErr error
	sends           int
	loginErr        error
}

func (f *fakeMessenger) SendMessage(context.Context, string, string) (string, error) {
	f.sends++
	return "message-id", f.sendErr
}
func (f *fakeMessenger) PinMessage(context.Context, string, string) error { return f.pinErr }
func (f *fakeMessenger) Login(context.Context, domain.Credentials) (domain.Auth, error) {
	return domain.Auth{}, f.loginErr
}
func (f *fakeMessenger) SetCookies([]*http.Cookie) error { return nil }

func handle(f *fakeMessenger) (models.SendAndPinMessageOutput, error) {
	h := NewSendAndPinMessageHandler(spm.NewSendAndPinMessageUseCase(nil, func() (spm.Session, error) { return f, nil }, domain.Credentials{}), &spm.Config{})
	input := models.SendAndPinMessageInput{}
	input.MessageToSend.GeneratedContent = "hello"
	return h.Handle(context.Background(), input)
}

// A pin failure must succeed, so the workflow goes on to record the send.
func TestHandle_PinFailureStillSucceeds(t *testing.T) {
	f := &fakeMessenger{pinErr: errors.New("pin failed")}
	out, err := handle(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.PinError == "" || f.sends != 1 {
		t.Errorf("PinError = %q, sends = %d", out.PinError, f.sends)
	}
}

func TestHandle_SendFailureFails(t *testing.T) {
	if _, err := handle(&fakeMessenger{sendErr: errors.New("send failed")}); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestHandle_LoginFailureSendsNothing(t *testing.T) {
	f := &fakeMessenger{loginErr: errors.New("bad password")}
	if _, err := handle(f); err == nil || f.sends != 0 {
		t.Fatalf("err = %v, sends = %d", err, f.sends)
	}
}
