package dynamoservice

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/domain"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/dynamo/dto"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/utils"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

type StoredNotificationService interface {
	GetProjectNotification(ctx context.Context, project domain.Project) (*domain.ProjectNotification, error)
	UpsertProjectNotification(ctx context.Context, projectNotification domain.ProjectNotification) (*domain.ProjectNotification, error)
}

const keySeparator = "#"

// sortKey is the ProjectDate attribute: the date plus the session ID, so that
// same-named sessions on one day get separate records.
func sortKey(date time.Time, projectId string) string {
	if projectId == "" {
		return utils.DateToString(date)
	}
	return utils.DateToString(date) + keySeparator + projectId
}

func (s *DynamoService) getItem(ctx context.Context, projectName, projectDate string) (*dto.ProjectNotification, error) {
	key, err := attributevalue.MarshalMap(map[string]string{
		"ProjectName": projectName,
		"ProjectDate": projectDate,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal key: %w", err)
	}

	resp, err := s.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(s.tableName),
		Key:       key,
	})
	if err != nil {
		return nil, fmt.Errorf("dynamo get item failed: %w", err)
	}
	if len(resp.Item) == 0 {
		return nil, nil
	}

	var pn dto.ProjectNotification
	if err := attributevalue.UnmarshalMap(resp.Item, &pn); err != nil {
		return nil, fmt.Errorf("failed to unmarshal item: %w", err)
	}
	return &pn, nil
}

func (s *DynamoService) GetProjectNotification(ctx context.Context, project domain.Project) (*domain.ProjectNotification, error) {
	if s.tableName == "" {
		return nil, fmt.Errorf("dynamo table name is required")
	}

	pn, err := s.getItem(ctx, project.Name, sortKey(project.Date, project.Id))
	if err != nil {
		return nil, err
	}

	// Records written before the ID was part of the key are keyed by date alone.
	// Use one only if it belongs to this session.
	if pn == nil && project.Id != "" {
		legacy, err := s.getItem(ctx, project.Name, utils.DateToString(project.Date))
		if err != nil {
			return nil, err
		}
		if legacy != nil && (legacy.ProjectId == project.Id || legacy.ProjectId == "") {
			legacy.ProjectId = project.Id
			pn = legacy
		}
	}

	if pn == nil {
		return nil, nil // row does not exist
	}

	projectDate, err := utils.StringToDate(strings.SplitN(pn.ProjectDate, keySeparator, 2)[0])
	if err != nil {
		return nil, fmt.Errorf("failed to parse project date: %w", err)
	}

	domainNotification := &domain.ProjectNotification{
		Name:             pn.ProjectName,
		Date:             projectDate,
		Id:               pn.ProjectId,
		HasSentWelcome:   pn.HasSentWelcome,
		HasSentReminder:  pn.HasSentReminder,
		HasSentThankYou:  pn.HasSentThankYou,
		ShouldStopNotify: pn.ShouldStopNotify,
	}

	return domainNotification, nil
}

func (s *DynamoService) UpsertProjectNotification(
	ctx context.Context,
	projectNotification domain.ProjectNotification,
) (*domain.ProjectNotification, error) {

	if s.tableName == "" {
		return nil, fmt.Errorf("dynamo table name is required")
	}

	now := time.Now().UTC().Format(time.RFC3339)

	item := dto.ProjectNotification{
		ProjectName:      projectNotification.Name,
		ProjectDate:      sortKey(projectNotification.Date, projectNotification.Id),
		ProjectId:        projectNotification.Id,
		HasSentWelcome:   projectNotification.HasSentWelcome,
		HasSentReminder:  projectNotification.HasSentReminder,
		HasSentThankYou:  projectNotification.HasSentThankYou,
		ShouldStopNotify: projectNotification.ShouldStopNotify,
		LastUpdated:      now,
	}

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal item: %w", err)
	}

	_, err = s.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(s.tableName),
		Item:      av,
	})
	if err != nil {
		return nil, fmt.Errorf("dynamo put item failed: %w", err)
	}

	result := &domain.ProjectNotification{
		Name:             item.ProjectName,
		Date:             projectNotification.Date,
		Id:               item.ProjectId,
		HasSentWelcome:   item.HasSentWelcome,
		HasSentReminder:  item.HasSentReminder,
		HasSentThankYou:  item.HasSentThankYou,
		ShouldStopNotify: item.ShouldStopNotify,
	}

	return result, nil
}
