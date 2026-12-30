package approvalcallback

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/sfn"
)

type fakeSFN struct {
	output string
	err    error
}

func (f *fakeSFN) SendTaskSuccess(_ context.Context, in *sfn.SendTaskSuccessInput, _ ...func(*sfn.Options)) (*sfn.SendTaskSuccessOutput, error) {
	f.output = *in.Output
	return &sfn.SendTaskSuccessOutput{}, f.err
}

func TestExecute(t *testing.T) {
	for _, action := range []string{"approve", "reject", "regenerate", "refine", "manual"} {
		t.Run(action, func(t *testing.T) {
			client := &fakeSFN{}
			if err := NewApprovalCallbackUseCase(client).Execute(context.Background(), "token", action, "rain", "hi"); err != nil {
				t.Fatal(err)
			}
			var got map[string]string
			if err := json.Unmarshal([]byte(client.output), &got); err != nil {
				t.Fatal(err)
			}
			if got["action"] != action || got["refinementContext"] != "rain" || got["manualMessage"] != "hi" {
				t.Errorf("output = %v", got)
			}
		})
	}
}

func TestExecute_Errors(t *testing.T) {
	tests := map[string]struct {
		token, action string
		sfnErr        error
	}{
		"no token":       {action: "approve"},
		"unknown action": {token: "t", action: "delete"},
		"expired token":  {token: "t", action: "approve", sfnErr: errors.New("TaskTimedOut")},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			u := NewApprovalCallbackUseCase(&fakeSFN{err: tt.sfnErr})
			if err := u.Execute(context.Background(), tt.token, tt.action, "", ""); err == nil {
				t.Fatal("expected error, got nil")
			}
		})
	}
}
