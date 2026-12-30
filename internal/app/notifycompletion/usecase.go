package notifycompletion

import (
	"context"
	"fmt"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/domain"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/notify"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/utils"
)

type NotifyCompletionUseCase struct {
	poster discord.Poster
}

func NewNotifyCompletionUseCase(poster discord.Poster) *NotifyCompletionUseCase {
	return &NotifyCompletionUseCase{poster: poster}
}

func (u *NotifyCompletionUseCase) Execute(
	ctx context.Context,
	notificationType domain.NotificationType,
	project domain.Project,
	mockMode bool,
	pinError string,
) error {
	msg := notify.Completion(notificationType.String(), project.Name, utils.DateToString(project.Date), mockMode, pinError)
	if err := u.poster.PostMessage(ctx, msg); err != nil {
		return fmt.Errorf("failed to post completion notification: %w", err)
	}
	return nil
}
