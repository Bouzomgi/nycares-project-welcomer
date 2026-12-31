package main

import (
	"context"
	"os"

	dlq "github.com/Bouzomgi/nycares-project-welcomer/internal/app/dlqnotifier"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/config"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/models"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
	"github.com/aws/aws-lambda-go/lambda"
)

func buildHandler() (*DLQNotifierHandler, error) {
	cfg, err := config.LoadConfig[dlq.Config]()
	if err != nil {
		return nil, err
	}

	usecase := dlq.NewDLQNotifierUseCase(discord.NewClient(cfg.Discord))
	return NewDLQNotifierHandler(usecase, cfg), nil
}

func main() {
	config.InitLogging()
	handler, err := buildHandler()
	if err != nil {
		panic(err)
	}

	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		err := handler.Handle(context.Background(), models.DLQNotifierInput{})
		if err != nil {
			panic(err)
		}
		return
	}

	lambda.Start(handler.Handle)
}
