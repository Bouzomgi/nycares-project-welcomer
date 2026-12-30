package sendandpinmessage

import (
	"context"
	"fmt"
	"strings"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/domain"
	httpservice "github.com/Bouzomgi/nycares-project-welcomer/internal/platform/http/service"
	s3service "github.com/Bouzomgi/nycares-project-welcomer/internal/platform/s3"
)

// PinError means the message was posted but could not be pinned. Callers must
// still record it as sent.
type PinError struct{ Err error }

func (e *PinError) Error() string { return "message sent but not pinned: " + e.Err.Error() }
func (e *PinError) Unwrap() error { return e.Err }

// Session is an HTTP session that can log in and then post messages.
type Session interface {
	httpservice.AuthService
	httpservice.MessageService
}

type SendAndPinMessageUseCase struct {
	s3Service  s3service.ContentService
	newSession func() (Session, error)
	creds      domain.Credentials
}

func NewSendAndPinMessageUseCase(s3Service s3service.ContentService, newSession func() (Session, error), creds domain.Credentials) *SendAndPinMessageUseCase {
	return &SendAndPinMessageUseCase{s3Service: s3Service, newSession: newSession, creds: creds}
}

func (u *SendAndPinMessageUseCase) Execute(ctx context.Context, projectId, channelId, messageRef, generatedContent, projectName string) error {

	messageContent := generatedContent
	if messageContent == "" {
		content, err := u.s3Service.GetMessageContent(ctx, messageRef)
		if err != nil {
			return err
		}
		messageContent = strings.ReplaceAll(content, "{{projectName}}", projectName)
	}

	// Log in now: approval can arrive long after the run's first login, and the
	// cookies from then may have expired.
	session, err := u.newSession()
	if err != nil {
		return err
	}
	if _, err := session.Login(ctx, u.creds); err != nil {
		return fmt.Errorf("login before send failed: %w", err)
	}

	messageId, err := session.SendMessage(ctx, channelId, messageContent)
	if err != nil {
		return err
	}

	if err := session.PinMessage(ctx, projectId, messageId); err != nil {
		return &PinError{Err: err}
	}

	return nil
}
