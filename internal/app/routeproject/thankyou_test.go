package routeproject

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/domain"
)

type noRecords struct{}

func (noRecords) GetProjectNotification(context.Context, domain.Project) (*domain.ProjectNotification, error) {
	return nil, nil
}

func (noRecords) UpsertProjectNotification(_ context.Context, n domain.ProjectNotification) (*domain.ProjectNotification, error) {
	return &n, nil
}

func TestThankYouToggle(t *testing.T) {
	today := time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC)
	project := domain.Project{Name: "Soup", Date: today, EndDateTime: today.Add(14 * time.Hour), IsTeamLeader: true}

	_, _, _, err := NewRouteProjectUseCase(noRecords{}, &today, 0, false).Execute(context.Background(), project)
	var disabled *ThankYouDisabled
	if !errors.As(err, &disabled) {
		t.Fatalf("disabled: err = %v", err)
	}

	_, messageType, _, err := NewRouteProjectUseCase(noRecords{}, &today, 0, true).Execute(context.Background(), project)
	if err != nil || messageType != domain.ThankYou {
		t.Fatalf("enabled: type = %v, err = %v", messageType, err)
	}
}
