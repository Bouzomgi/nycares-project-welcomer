package notifycompletion

import (
	"context"
	"fmt"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/domain"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/email"
	snsservice "github.com/Bouzomgi/nycares-project-welcomer/internal/platform/sns"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/utils"
)

type NotifyCompletionUseCase struct {
	snsSrv snsservice.NotificationService
}

func NewNotifyCompletionUseCase(snsSrv snsservice.NotificationService) *NotifyCompletionUseCase {
	return &NotifyCompletionUseCase{
		snsSrv: snsSrv,
	}
}

func (u *NotifyCompletionUseCase) Execute(
	ctx context.Context,
	notificationType domain.NotificationType,
	project domain.Project,
	mockMode bool,
	pinError string,
) error {

	projectDate := utils.DateToString(project.Date)
	subject, plainText, htmlBody, err := email.Completion(notificationType.String(), project.Name, projectDate, mockMode)
	if err != nil {
		return fmt.Errorf("failed to render completion email: %w", err)
	}

	if pinError != "" {
		subject = "Message sent, but not pinned"
		warning := "The message was sent but could not be pinned. Pin it by hand; do not resend."
		plainText += "\n\n" + warning
		htmlBody += "<p><strong>" + warning + "</strong></p>"
	}

	_, err = u.snsSrv.PublishHTMLEmailNotification(ctx, plainText, htmlBody, subject)
	if err != nil {
		return fmt.Errorf("failed to publish completion notification: %w", err)
	}

	return nil
}
