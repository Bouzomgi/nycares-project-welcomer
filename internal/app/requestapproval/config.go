package requestapproval

import "github.com/Bouzomgi/nycares-project-welcomer/internal/platform/discord"

type Config struct {
	Discord discord.Config `mapstructure:"discord"`
	AWS     struct {
		Dynamo struct {
			TableName string `mapstructure:"tableName"`
		} `mapstructure:"dynamo"`
		S3 struct {
			Endpoint   string `mapstructure:"endpoint,omitempty"`
			BucketName string `mapstructure:"bucketName"`
		} `mapstructure:"s3"`
	} `mapstructure:"aws"`
	Mock struct {
		SendMessage bool `mapstructure:"sendMessage,omitempty"`
	} `mapstructure:"mock"`
}
