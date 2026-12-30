// opsalerts posts CloudWatch alarms from the ops topic to Discord.
package main

import (
	"github.com/Bouzomgi/nycares-project-welcomer/internal/config"
	"github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"
	"github.com/aws/aws-lambda-go/lambda"
)

type Config struct {
	Discord discord.Config `mapstructure:"discord"`
}

func main() {
	config.InitLogging()
	cfg, err := config.LoadConfig[Config]()
	if err != nil {
		panic(err)
	}
	lambda.Start(NewHandler(discord.NewClient(cfg.Discord)))
}
