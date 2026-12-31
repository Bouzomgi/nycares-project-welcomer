package notifycompletion

import "github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"

type Config struct {
	Discord discord.Config `mapstructure:"discord"`
	Mock    struct {
		SendMessage bool `mapstructure:"sendMessage,omitempty"`
	} `mapstructure:"mock"`
}
