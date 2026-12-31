package main

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

type failingSender struct{ calls int }

func (f *failingSender) SendHTMLEmail(context.Context, string, string, string) error {
	f.calls++
	return errors.New("MessageRejected")
}

func (f *failingSender) SendPlainEmail(context.Context, string, string) error {
	f.calls++
	return errors.New("MessageRejected")
}

// A failed send must surface as an error after one attempt, leaving retries to
// Lambda. The handler has no publisher, so it cannot re-trigger itself.
func TestHandle_SendFailureIsReturned(t *testing.T) {
	html := events.SNSEntity{
		Message:           `{"htmlBody":"<p>hi</p>","plainText":"hi"}`,
		MessageAttributes: map[string]interface{}{"format": map[string]interface{}{"Value": "html"}},
	}
	for name, msg := range map[string]events.SNSEntity{"html": html, "plain": {Message: "hi"}} {
		t.Run(name, func(t *testing.T) {
			sender := &failingSender{}
			err := NewSESForwarderHandler(sender).Handle(context.Background(), events.SNSEvent{
				Records: []events.SNSEventRecord{{SNS: msg}},
			})
			if err == nil {
				t.Fatal("expected error, got nil")
			}
			if sender.calls != 1 {
				t.Errorf("send calls = %d, want 1", sender.calls)
			}
		})
	}
}
