package dynamoservice

import (
	"context"
	"testing"
	"time"

	"github.com/Bouzomgi/nycares-project-welcomer/internal/domain"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// fakeTable stores items by their composite key.
type fakeTable map[string]map[string]types.AttributeValue

func itemKey(m map[string]types.AttributeValue) string {
	return m["ProjectName"].(*types.AttributeValueMemberS).Value + "|" + m["ProjectDate"].(*types.AttributeValueMemberS).Value
}

func (f fakeTable) GetItem(_ context.Context, in *dynamodb.GetItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error) {
	return &dynamodb.GetItemOutput{Item: f[itemKey(in.Key)]}, nil
}

func (f fakeTable) PutItem(_ context.Context, in *dynamodb.PutItemInput, _ ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error) {
	f[itemKey(in.Item)] = in.Item
	return &dynamodb.PutItemOutput{}, nil
}

func TestSameNamedSessionsAreTrackedSeparately(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC)
	svc := &DynamoService{client: fakeTable{}, tableName: "t"}

	if _, err := svc.UpsertProjectNotification(ctx, domain.ProjectNotification{Name: "Soup", Date: date, Id: "am", HasSentWelcome: true}); err != nil {
		t.Fatal(err)
	}

	am, err := svc.GetProjectNotification(ctx, domain.Project{Name: "Soup", Date: date, Id: "am"})
	if err != nil || am == nil || !am.HasSentWelcome || !am.Date.Equal(date) {
		t.Fatalf("morning session: got %+v, err %v", am, err)
	}
	pm, err := svc.GetProjectNotification(ctx, domain.Project{Name: "Soup", Date: date, Id: "pm"})
	if err != nil || pm != nil {
		t.Fatalf("evening session should have no record: got %+v, err %v", pm, err)
	}
}

func TestLegacyDateOnlyRecordIsHonored(t *testing.T) {
	ctx := context.Background()
	date := time.Date(2025, 3, 15, 0, 0, 0, 0, time.UTC)
	table := fakeTable{"Soup|2025-03-15": {
		"ProjectName":    &types.AttributeValueMemberS{Value: "Soup"},
		"ProjectDate":    &types.AttributeValueMemberS{Value: "2025-03-15"},
		"ProjectId":      &types.AttributeValueMemberS{Value: "am"},
		"HasSentWelcome": &types.AttributeValueMemberBOOL{Value: true},
	}}
	svc := &DynamoService{client: table, tableName: "t"}

	am, err := svc.GetProjectNotification(ctx, domain.Project{Name: "Soup", Date: date, Id: "am"})
	if err != nil || am == nil || !am.HasSentWelcome {
		t.Fatalf("existing send must not repeat: got %+v, err %v", am, err)
	}
	pm, err := svc.GetProjectNotification(ctx, domain.Project{Name: "Soup", Date: date, Id: "pm"})
	if err != nil || pm != nil {
		t.Fatalf("legacy record belongs to another session: got %+v, err %v", pm, err)
	}
}
