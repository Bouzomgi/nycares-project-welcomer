package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"

	ac "github.com/Bouzomgi/nycares-project-welcomer/internal/app/approvalcallback"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/config"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/awsconfig"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
	dynamoservice "github.com/Bouzomgi/nycares-project-welcomer/internal/platform/dynamo/service"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/sfn"
)

func buildHandler() (*ApprovalCallbackHandler, error) {
	cfg, err := config.LoadConfig[ac.Config]()
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	awsCfg, err := awsconfig.LoadAWSConfigFromConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	sfnClient := sfn.NewFromConfig(awsCfg)
	dynamoSvc := dynamoservice.NewDynamoService(dynamodb.NewFromConfig(awsCfg), cfg.AWS.Dynamo.TableName)

	usecase := ac.NewApprovalCallbackUseCase(sfnClient)
	return NewApprovalCallbackHandler(usecase, cfg, dynamoSvc, discord.NewClient(cfg.Discord.Config)), nil
}

func main() {
	config.InitLogging()
	handler, err := buildHandler()
	if err != nil {
		panic(err)
	}

	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		output, err := handler.Handle(context.Background(), events.APIGatewayProxyRequest{})
		if err != nil {
			panic(err)
		}
		if data, err := json.MarshalIndent(output, "", "  "); err != nil {
			slog.Warn("failed to marshal output for logging", "error", err)
		} else {
			fmt.Println(string(data))
		}
		return
	}

	lambda.Start(handler.Handle)
}
