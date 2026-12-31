package main

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/aws/aws-lambda-go/events"
)

type emailSender interface {
	SendHTMLEmail(ctx context.Context, subject, htmlBody, plainText string) error
	SendPlainEmail(ctx context.Context, subject, body string) error
}

// SESForwarderHandler subscribes to the notifications topic. It must never
// publish to that topic: a failing send would then invoke it again, forever.
// Failures are returned so Lambda retries a bounded number of times.
type SESForwarderHandler struct {
	sesSvc emailSender
}

func NewSESForwarderHandler(sesSvc emailSender) *SESForwarderHandler {
	return &SESForwarderHandler{sesSvc: sesSvc}
}

type htmlPayload struct {
	HTMLBody  string `json:"htmlBody"`
	PlainText string `json:"plainText"`
}

func (h *SESForwarderHandler) Handle(ctx context.Context, event events.SNSEvent) error {
	for _, record := range event.Records {
		msg := record.SNS
		subject := msg.Subject
		if subject == "" {
			subject = "(no subject)"
		}

		attr, hasFormat := msg.MessageAttributes["format"]
		attrMap, attrIsMap := attr.(map[string]interface{})
		if hasFormat && attrIsMap && attrMap["Value"] == "html" {
			var payload htmlPayload
			if err := json.Unmarshal([]byte(msg.Message), &payload); err != nil {
				slog.Error("sesforwarder failed to parse HTML payload", "error", err)
				return err
			}
			if err := h.sesSvc.SendHTMLEmail(ctx, subject, payload.HTMLBody, payload.PlainText); err != nil {
				slog.Error("sesforwarder failed to send HTML email", "error", err)
				return err
			}
		} else {
			if err := h.sesSvc.SendPlainEmail(ctx, subject, msg.Message); err != nil {
				slog.Error("sesforwarder failed to send plain email", "error", err)
				return err
			}
		}

		slog.Info("sesforwarder sent email", "subject", subject, "messageId", msg.MessageID)
	}
	return nil
}
