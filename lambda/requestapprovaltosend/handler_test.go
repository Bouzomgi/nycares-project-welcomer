package main

import (
	"context"
	"testing"

	ra "github.com/Bouzomgi/nycares-project-welcomer/internal/app/requestapproval"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/models"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
)

type nop struct{}

func (nop) PostMessage(context.Context, discord.Message) error  { return nil }
func (nop) SaveTaskToken(context.Context, string, string) error { return nil }

func TestHandle(t *testing.T) {
	h := NewRequestApprovalHandler(ra.NewRequestApprovalUseCase(nop{}, nil, nop{}), &ra.Config{})
	input := models.RequestApprovalInput{TaskToken: "t", ExecutionId: "e"}
	input.MessageToSend.GeneratedContent = "hi"

	out, err := h.Handle(context.Background(), input)
	if err != nil || out.ExecutionId != "e" || out.MessageToSend.GeneratedContent != "hi" {
		t.Fatalf("out = %+v, err = %v", out, err)
	}

	input.TaskToken = ""
	if _, err := h.Handle(context.Background(), input); err == nil {
		t.Fatal("expected error without task token")
	}
}
