package requestapproval

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"testing"
)

type fakeContent struct{ err error }

func (f fakeContent) GetMessageContent(context.Context, string) (string, error) {
	return "Welcome to {{projectName}}!", f.err
}

type fakeNotifier struct {
	plainText, htmlBody string
	err                 error
}

func (f *fakeNotifier) PublishHTMLEmailNotification(_ context.Context, plainText, htmlBody, _ string) (string, error) {
	f.plainText, f.htmlBody = plainText, htmlBody
	return "id", f.err
}

func execute(n *fakeNotifier, c fakeContent, token, generated string) error {
	endpoint := url.URL{Scheme: "https", Host: "example.com", Path: "/prod/"}
	return NewRequestApprovalUseCase(n, c, "s3").Execute(context.Background(), endpoint, token, "Soup", "2025-03-15", "welcome", "ref", generated, false)
}

func TestExecute(t *testing.T) {
	n := &fakeNotifier{}
	if err := execute(n, fakeContent{}, "token", ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(n.plainText, "Welcome to Soup!") {
		t.Errorf("plain text missing message: %q", n.plainText)
	}
	for _, want := range []string{"https://example.com/prod/callback?", "action=approve", "action=reject"} {
		if !strings.Contains(n.htmlBody, want) {
			t.Errorf("html missing %q", want)
		}
	}
}

func TestExecute_Errors(t *testing.T) {
	boom := errors.New("boom")
	tests := map[string]error{
		"no token":       execute(&fakeNotifier{}, fakeContent{}, "", ""),
		"template fetch": execute(&fakeNotifier{}, fakeContent{err: boom}, "token", ""),
		"publish":        execute(&fakeNotifier{err: boom}, fakeContent{}, "token", "hi"),
	}
	for name, err := range tests {
		if err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}
