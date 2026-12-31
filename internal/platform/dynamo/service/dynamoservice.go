package dynamoservice

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

type dynamoClient interface {
	GetItem(ctx context.Context, params *dynamodb.GetItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.GetItemOutput, error)
	PutItem(ctx context.Context, params *dynamodb.PutItemInput, optFns ...func(*dynamodb.Options)) (*dynamodb.PutItemOutput, error)
}

type DynamoService struct {
	client    dynamoClient
	tableName string
}

func NewDynamoService(client *dynamodb.Client, tableName string) *DynamoService {
	return &DynamoService{
		client:    client,
		tableName: tableName,
	}
}
