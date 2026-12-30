package requestapproval

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/notify"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
	s3service "github.com/Bouzomgi/nycares-project-welcomer/internal/platform/s3"
)

type TokenStore interface {
	SaveTaskToken(ctx context.Context, approvalID, taskToken string) error
}

type RequestApprovalUseCase struct {
	poster discord.Poster
	s3Srv  s3service.ContentService
	tokens TokenStore
}

func NewRequestApprovalUseCase(poster discord.Poster, s3Srv s3service.ContentService, tokens TokenStore) *RequestApprovalUseCase {
	return &RequestApprovalUseCase{poster: poster, s3Srv: s3Srv, tokens: tokens}
}

func (u *RequestApprovalUseCase) Execute(ctx context.Context, taskToken, projectName, projectDate, messageType, templateRef, generatedContent string, mockMode bool) error {

	if taskToken == "" {
		return fmt.Errorf("taskToken must be defined")
	}

	messageContent := generatedContent
	if messageContent == "" {
		content, err := u.s3Srv.GetMessageContent(ctx, templateRef)
		if err != nil {
			return fmt.Errorf("failed to fetch message content: %w", err)
		}
		messageContent = strings.ReplaceAll(content, "{{projectName}}", projectName)
	}

	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return fmt.Errorf("failed to create approval id: %w", err)
	}
	approvalID := hex.EncodeToString(raw)

	// Save first, so a button can never be clicked before its token exists.
	if err := u.tokens.SaveTaskToken(ctx, approvalID, taskToken); err != nil {
		return err
	}

	msg := notify.ApprovalRequest(projectName, projectDate, messageType, messageContent, approvalID, mockMode)
	if err := u.poster.PostMessage(ctx, msg); err != nil {
		return fmt.Errorf("failed to post approval request: %w", err)
	}

	return nil
}
