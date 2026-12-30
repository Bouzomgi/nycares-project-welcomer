package main

import (
	"context"
	"log/slog"

	rm "github.com/Bouzomgi/nycares-project-welcomer/internal/app/recordmessage"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/config"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/domain"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/models"
)

type RecordMessageHandler struct {
	usecase *rm.RecordMessageUseCase
	cfg     *rm.Config
}

func NewRecordMessageHandler(u *rm.RecordMessageUseCase, cfg *rm.Config) *RecordMessageHandler {
	return &RecordMessageHandler{usecase: u, cfg: cfg}
}

func (h *RecordMessageHandler) Handle(ctx context.Context, input models.RecordMessageInput) (models.RecordMessageOutput, error) {
	slog.Info("recordmessage handler invoked", "executionId", input.ExecutionId)

	ctx, cancel := config.HandlerDeadline(ctx, config.DefaultHandlerTimeout)
	defer cancel()

	domainProjectNotification, err := models.ConvertModelProjectNotification(input.ExistingProjectNotification)
	if err != nil {
		slog.Error("recordmessage failed to convert notification", "executionId", input.ExecutionId, "error", err)
		return models.RecordMessageOutput{}, err
	}

	notificationType, err := domain.ParseNotificationType(input.MessageToSend.Type)
	if err != nil {
		slog.Error("recordmessage invalid notification type", "executionId", input.ExecutionId, "error", err)
		return models.RecordMessageOutput{}, err
	}

	updatedProjectNotification, err := h.usecase.Execute(ctx, domainProjectNotification, notificationType)
	if err != nil {
		slog.Error("recordmessage failed", "executionId", input.ExecutionId, "error", err)
		return models.RecordMessageOutput{}, err
	}

	slog.Info("recordmessage succeeded", "executionId", input.ExecutionId)

	outputProjectNotification := models.ConvertDomainProjectNotification(updatedProjectNotification)

	output := models.RecordMessageOutput{
		Auth:                        input.Auth,
		ExistingProjectNotification: input.ExistingProjectNotification,
		MessageToSend:               input.MessageToSend,
		RecordedProjectNotification: outputProjectNotification,
		ExecutionId:                 input.ExecutionId,
		PinError:                    input.PinError,
	}

	return output, nil
}
