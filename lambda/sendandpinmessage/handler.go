package main

import (
	"context"
	"errors"
	"log/slog"

	spm "github.com/Bouzomgi/nycares-project-welcomer/internal/app/sendandpinmessage"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/config"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/models"
)

type SendAndPinMessageHandler struct {
	usecase *spm.SendAndPinMessageUseCase
	cfg     *spm.Config
}

func NewSendAndPinMessageHandler(u *spm.SendAndPinMessageUseCase, cfg *spm.Config) *SendAndPinMessageHandler {
	return &SendAndPinMessageHandler{usecase: u, cfg: cfg}
}

func (h *SendAndPinMessageHandler) Handle(ctx context.Context, input models.SendAndPinMessageInput) (models.SendAndPinMessageOutput, error) {
	slog.Info("sendandpinmessage handler invoked", "executionId", input.ExecutionId, "projectId", input.ExistingProjectNotification.Id)

	ctx, cancel := config.HandlerDeadline(ctx, config.HTTPHandlerTimeout)
	defer cancel()

	auth := models.ConvertAuth(input.Auth)

	err := h.usecase.Execute(ctx, auth, input.ExistingProjectNotification.Id, input.ExistingProjectNotification.ChannelId, input.MessageToSend.TemplateRef, input.MessageToSend.GeneratedContent, input.ExistingProjectNotification.Name)
	var pinErr *spm.PinError
	if errors.As(err, &pinErr) {
		// Failing here would skip RecordMessage and let a later run send again.
		slog.Warn("sendandpinmessage sent but not pinned", "executionId", input.ExecutionId, "error", pinErr)
		input.PinError = pinErr.Error()
	} else if err != nil {
		slog.Error("sendandpinmessage failed", "executionId", input.ExecutionId, "error", err)
		return models.SendAndPinMessageOutput{}, err
	}

	slog.Info("sendandpinmessage succeeded", "executionId", input.ExecutionId)
	sendAndPinMessageOutput := models.SendAndPinMessageOutput(input)

	return sendAndPinMessageOutput, nil
}
