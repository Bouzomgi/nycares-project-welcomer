package dlqnotifier

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/models"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/notify"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
)

type DLQNotifierUseCase struct {
	poster discord.Poster
}

func NewDLQNotifierUseCase(poster discord.Poster) *DLQNotifierUseCase {
	return &DLQNotifierUseCase{poster: poster}
}

func (u *DLQNotifierUseCase) Execute(ctx context.Context, errorInfo models.DLQNotifierInput) error {
	// Extract errorMessage from the Cause JSON blob if possible.
	errorMessage := errorInfo.Cause
	var cause struct {
		ErrorMessage string `json:"errorMessage"`
	}
	if err := json.Unmarshal([]byte(errorInfo.Cause), &cause); err == nil && cause.ErrorMessage != "" {
		errorMessage = cause.ErrorMessage
	}

	if err := u.poster.PostMessage(ctx, notify.WorkflowFailed(errorInfo.FailedStep, errorMessage)); err != nil {
		return fmt.Errorf("failed to post DLQ notification: %w", err)
	}

	return nil
}
