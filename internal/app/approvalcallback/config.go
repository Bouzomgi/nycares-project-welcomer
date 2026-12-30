package approvalcallback

import "github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"

type Config struct {
	Discord struct {
		PublicKey string `mapstructure:"publicKey"`
		// Comma-separated Discord user IDs allowed to approve.
		AllowedUserIDs string `mapstructure:"allowedUserIds"`
		// Used to report failures to the channel.
		discord.Config `mapstructure:",squash"`
	} `mapstructure:"discord"`
	AWS struct {
		Credentials struct {
			AccessKeyID     string `mapstructure:"accessKeyID,omitempty"`
			SecretAccessKey string `mapstructure:"secretAccessKey,omitempty"`
			Region          string `mapstructure:"region,omitempty"`
		} `mapstructure:"credentials"`
		Dynamo struct {
			TableName string `mapstructure:"tableName"`
		} `mapstructure:"dynamo"`
	} `mapstructure:"aws"`
}
