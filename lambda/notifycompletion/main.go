package main

import (
	"context"
	"os"

	nc "github.com/Bouzomgi/nycares-project-welcomer/internal/app/notifycompletion"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/config"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/models"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
	"github.com/aws/aws-lambda-go/lambda"
)

func buildHandler() (*NotifyCompletionHandler, error) {
	cfg, err := config.LoadConfig[nc.Config]()
	if err != nil {
		return nil, err
	}

	usecase := nc.NewNotifyCompletionUseCase(discord.NewClient(cfg.Discord))
	return NewNotifyCompletionHandler(usecase, cfg), nil
}

func main() {
	config.InitLogging()
	handler, err := buildHandler()
	if err != nil {
		panic(err)
	}

	if os.Getenv("AWS_LAMBDA_FUNCTION_NAME") == "" {
		err := handler.Handle(context.Background(), models.NotifyCompletionInput{})
		if err != nil {
			panic(err)
		}
		return
	}

	lambda.Start(handler.Handle)
}
