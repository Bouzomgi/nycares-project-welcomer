package main

import (
	"context"
	"encoding/json"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
	"github.com/aws/aws-lambda-go/events"
)

// NewHandler must not publish to SNS: it subscribes to a topic itself.
func NewHandler(poster discord.Poster) func(context.Context, events.SNSEvent) error {
	return func(ctx context.Context, event events.SNSEvent) error {
		for _, record := range event.Records {
			if err := poster.PostMessage(ctx, discord.Message{Content: describe(record.SNS.Message)}); err != nil {
				return err // Lambda retries a bounded number of times.
			}
		}
		return nil
	}
}

// describe formats a CloudWatch alarm; anything else is passed through.
func describe(message string) string {
	var alarm struct {
		AlarmName, AlarmDescription, NewStateValue, NewStateReason string
	}
	if json.Unmarshal([]byte(message), &alarm) == nil && alarm.AlarmName != "" {
		message = "🚨 **" + alarm.NewStateValue + ":** " + alarm.AlarmDescription + "\n" + alarm.AlarmName + "\n" + alarm.NewStateReason
	}
	return discord.Truncate(message, 2000)
}
