package dynamoservice

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// A Discord button can carry 100 characters, far less than a task token, so
// tokens are stored in the notifications table under a key no project uses.
const approvalSortKey = "approval"

func approvalName(id string) string { return "approval#" + id }

type approvalItem struct {
	ProjectName string
	ProjectDate string
	TaskToken   string
	LastUpdated string
}

func (s *DynamoService) SaveTaskToken(ctx context.Context, approvalID, taskToken string) error {
	item, err := attributevalue.MarshalMap(approvalItem{
		ProjectName: approvalName(approvalID),
		ProjectDate: approvalSortKey,
		TaskToken:   taskToken,
		LastUpdated: time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return fmt.Errorf("failed to marshal approval: %w", err)
	}
	if _, err := s.client.PutItem(ctx, &dynamodb.PutItemInput{TableName: aws.String(s.tableName), Item: item}); err != nil {
		return fmt.Errorf("failed to save approval: %w", err)
	}
	return nil
}

// GetTaskToken returns "" if there is no such approval.
func (s *DynamoService) GetTaskToken(ctx context.Context, approvalID string) (string, error) {
	key, err := attributevalue.MarshalMap(map[string]string{
		"ProjectName": approvalName(approvalID),
		"ProjectDate": approvalSortKey,
	})
	if err != nil {
		return "", fmt.Errorf("failed to marshal approval key: %w", err)
	}
	resp, err := s.client.GetItem(ctx, &dynamodb.GetItemInput{TableName: aws.String(s.tableName), Key: key})
	if err != nil {
		return "", fmt.Errorf("failed to read approval: %w", err)
	}
	var item approvalItem
	if err := attributevalue.UnmarshalMap(resp.Item, &item); err != nil {
		return "", fmt.Errorf("failed to unmarshal approval: %w", err)
	}
	return item.TaskToken, nil
}
