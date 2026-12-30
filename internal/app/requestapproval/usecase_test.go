package requestapproval

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
)

type fakeContent struct{ err error }

func (f fakeContent) GetMessageContent(context.Context, string) (string, error) {
	return "Welcome to {{projectName}}!", f.err
}

type fakePoster struct {
	msg discord.Message
	err error
}

func (f *fakePoster) PostMessage(_ context.Context, msg discord.Message) error {
	f.msg = msg
	return f.err
}

type fakeTokens struct {
	saved map[string]string
	err   error
}

func (f *fakeTokens) SaveTaskToken(_ context.Context, id, token string) error {
	if f.saved == nil {
		f.saved = map[string]string{}
	}
	f.saved[id] = token
	return f.err
}

func execute(p *fakePoster, c fakeContent, s *fakeTokens, token, messageType string) error {
	return NewRequestApprovalUseCase(p, c, s).Execute(context.Background(), token, "Soup", "2025-03-15", messageType, "ref", "", false)
}

func TestExecute(t *testing.T) {
	for messageType, wantButtons := range map[string]int{"welcome": 2, "thankYou": 5} {
		p, s := &fakePoster{}, &fakeTokens{}
		if err := execute(p, fakeContent{}, s, "the-token", messageType); err != nil {
			t.Fatal(err)
		}
		if p.msg.Embeds[0].Description != "Welcome to Soup!" {
			t.Errorf("description = %q", p.msg.Embeds[0].Description)
		}
		buttons := p.msg.Components[0].Components
		if len(buttons) != wantButtons {
			t.Fatalf("%s: buttons = %d, want %d", messageType, len(buttons), wantButtons)
		}
		for _, b := range buttons {
			_, id, _ := strings.Cut(b.CustomID, ":")
			if s.saved[id] != "the-token" || len(b.CustomID) > 100 {
				t.Errorf("button %q does not lead to the token", b.CustomID)
			}
		}
	}
}

func TestExecute_Errors(t *testing.T) {
	boom := errors.New("boom")
	tests := map[string]error{
		"no token":       execute(&fakePoster{}, fakeContent{}, &fakeTokens{}, "", "welcome"),
		"template fetch": execute(&fakePoster{}, fakeContent{err: boom}, &fakeTokens{}, "t", "welcome"),
		"token save":     execute(&fakePoster{}, fakeContent{}, &fakeTokens{err: boom}, "t", "welcome"),
		"post":           execute(&fakePoster{err: boom}, fakeContent{}, &fakeTokens{}, "t", "welcome"),
	}
	for name, err := range tests {
		if err == nil {
			t.Errorf("%s: expected error, got nil", name)
		}
	}
}
