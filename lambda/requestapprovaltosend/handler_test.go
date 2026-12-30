package main

import (
	"context"
	"testing"

	ra "github.com/Bouzomgi/nycares-project-welcomer/internal/app/requestapproval"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/models"
)

type nopNotifier struct{}

func (nopNotifier) PublishHTMLEmailNotification(context.Context, string, string, string) (string, error) {
	return "id", nil
}

func TestHandle(t *testing.T) {
	h := NewRequestApprovalHandler(ra.NewRequestApprovalUseCase(nopNotifier{}, nil, ""), &ra.Config{})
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
