package main

import (
	"context"
	"testing"

	ac "github.com/Bouzomgi/nycares-project-welcomer/internal/app/approvalcallback"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
)

type countingSFN struct{ calls int }

func (c *countingSFN) SendTaskSuccess(context.Context, *sfn.SendTaskSuccessInput, ...func(*sfn.Options)) (*sfn.SendTaskSuccessOutput, error) {
	c.calls++
	return &sfn.SendTaskSuccessOutput{}, nil
}

func TestHandle(t *testing.T) {
	tests := []struct {
		name, body string
		wantStatus int
		wantCalls  int
	}{
		{"approve", "secret=s3&token=t&action=approve", 200, 1},
		{"wrong secret", "secret=nope&token=t&action=approve", 403, 0},
		{"missing secret", "token=t&action=approve", 403, 0},
		{"missing token", "secret=s3&action=approve", 400, 0},
		{"empty manual message", "secret=s3&token=t&action=manual", 400, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &countingSFN{}
			cfg := &ac.Config{}
			cfg.AWS.SF.ApprovalSecret = "s3"
			h := NewApprovalCallbackHandler(ac.NewApprovalCallbackUseCase(client), cfg, nil)

			resp, err := h.Handle(context.Background(), events.APIGatewayProxyRequest{Body: tt.body})
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != tt.wantStatus || client.calls != tt.wantCalls {
				t.Errorf("status = %d, calls = %d", resp.StatusCode, client.calls)
			}
		})
	}
}
