package sendandpinmessage

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/domain"
)

type fakeContent struct {
	content string
	err     error
}

func (f fakeContent) GetMessageContent(context.Context, string) (string, error) {
	return f.content, f.err
}

type fakeSession struct{ sent string }

func (f *fakeSession) Login(context.Context, domain.Credentials) (domain.Auth, error) {
	return domain.Auth{}, nil
}
func (f *fakeSession) SendMessage(_ context.Context, _, message string) (string, error) {
	f.sent = message
	return "id", nil
}
func (f *fakeSession) PinMessage(context.Context, string, string) error { return nil }
func (f *fakeSession) SetCookies([]*http.Cookie) error                  { return nil }

func TestExecute_Content(t *testing.T) {
	tests := []struct {
		name, generated, want string
		content               fakeContent
		wantErr               bool
	}{
		{name: "template is interpolated", content: fakeContent{content: "Welcome to {{projectName}}!"}, want: "Welcome to Soup!"},
		{name: "generated content wins", generated: "Thanks!", content: fakeContent{err: errors.New("unused")}, want: "Thanks!"},
		{name: "missing template sends nothing", content: fakeContent{err: errors.New("not found")}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			session := &fakeSession{}
			u := NewSendAndPinMessageUseCase(tt.content, func() (Session, error) { return session, nil }, domain.Credentials{})

			err := u.Execute(context.Background(), "project", "channel", "ref", tt.generated, "Soup")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if session.sent != tt.want {
				t.Errorf("sent = %q, want %q", session.sent, tt.want)
			}
		})
	}
}
