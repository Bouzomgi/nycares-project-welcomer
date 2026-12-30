package main

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	ac "github.com/Bouzomgi/nycares-project-welcomer/internal/app/approvalcallback"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
)

type fakeSFN struct {
	outputs []string
	err     error
}

func (f *fakeSFN) SendTaskSuccess(_ context.Context, in *sfn.SendTaskSuccessInput, _ ...func(*sfn.Options)) (*sfn.SendTaskSuccessOutput, error) {
	f.outputs = append(f.outputs, *in.Output)
	return &sfn.SendTaskSuccessOutput{}, f.err
}

type fakeTokens map[string]string

func (f fakeTokens) GetTaskToken(_ context.Context, id string) (string, error) { return f[id], nil }

func TestHandle(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	click := func(user, customID string) string {
		return `{"type":3,"member":{"user":{"id":"` + user + `"}},"data":{"custom_id":"` + customID + `"},"message":{"content":"Approval needed"}}`
	}
	submit := func(customID, text string) string {
		return `{"type":5,"user":{"id":"me"},"data":{"custom_id":"` + customID + `","components":[{"type":18,"component":{"type":4,"custom_id":"text","value":"` + text + `"}}]}}`
	}

	tests := []struct {
		name, body string
		unsigned   bool
		sfnErr     error
		wantStatus int
		wantBody   string
		wantOutput string
	}{
		{name: "ping", body: `{"type":1}`, wantStatus: 200, wantBody: `{"type":1}`},
		{name: "bad signature", body: click("me", "approve:a1"), unsigned: true, wantStatus: 401},
		{name: "other user", body: click("intruder", "approve:a1"), wantStatus: 200, wantBody: "not allowed"},
		{name: "approve", body: click("me", "approve:a1"), wantStatus: 200, wantBody: `"components":[]`, wantOutput: `"action":"approve"`},
		{name: "reject", body: click("me", "reject:a1"), wantStatus: 200, wantBody: "Rejected", wantOutput: `"action":"reject"`},
		{name: "refine opens modal", body: click("me", "refine:a1"), wantStatus: 200, wantBody: `"type":9`},
		{name: "refine submit", body: submit("refine:a1", "rain"), wantStatus: 200, wantBody: `"type":7`, wantOutput: `"refinementContext":"rain"`},
		{name: "manual submit", body: submit("manual:a1", "thanks"), wantStatus: 200, wantBody: `"type":7`, wantOutput: `"manualMessage":"thanks"`},
		{name: "empty submit", body: submit("manual:a1", "  "), wantStatus: 200, wantBody: "Nothing was entered"},
		{name: "unknown approval", body: click("me", "approve:zz"), wantStatus: 200, wantBody: "not found"},
		{name: "expired token", body: click("me", "approve:a1"), sfnErr: errors.New("TaskTimedOut"), wantStatus: 200, wantBody: "may have expired", wantOutput: `"action":"approve"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &fakeSFN{err: tt.sfnErr}
			cfg := &ac.Config{}
			cfg.Discord.PublicKey = hex.EncodeToString(pub)
			cfg.Discord.AllowedUserIDs = "someone, me"
			h := NewApprovalCallbackHandler(ac.NewApprovalCallbackUseCase(client), cfg, fakeTokens{"a1": "token"}, nil)

			sig := hex.EncodeToString(ed25519.Sign(priv, []byte("1"+tt.body)))
			if tt.unsigned {
				sig = strings.Repeat("0", 128)
			}
			resp, err := h.Handle(context.Background(), events.APIGatewayProxyRequest{
				Body:    tt.body,
				Headers: map[string]string{"x-signature-ed25519": sig, "x-signature-timestamp": "1"},
			})
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != tt.wantStatus || !strings.Contains(resp.Body, tt.wantBody) {
				t.Errorf("status = %d, body = %s", resp.StatusCode, resp.Body)
			}
			got := strings.Join(client.outputs, "")
			if (tt.wantOutput == "" && got != "") || !strings.Contains(got, tt.wantOutput) {
				t.Errorf("task output = %q, want %q", got, tt.wantOutput)
			}
		})
	}
}
