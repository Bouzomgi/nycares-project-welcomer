package routeproject

type Config struct {
	AWS struct {
		Credentials struct {
			AccessKeyID     string `mapstructure:"accessKeyID,omitempty"`
			SecretAccessKey string `mapstructure:"secretAccessKey,omitempty"`
			Region          string `mapstructure:"region,omitempty"`
		} `mapstructure:"credentials"`
		Dynamo struct {
			TableName string `mapstructure:"tableName"`
			Region    string `mapstructure:"region"`
			Endpoint  string `mapstructure:"endpoint,omitempty"`
		} `mapstructure:"dynamo"`
	} `mapstructure:"aws"`
	CurrentDate              string `mapstructure:"currentDate,omitempty"`
	ThankYouJitterMaxMinutes int    `mapstructure:"thankYouJitterMaxMinutes,omitempty"`
	// Thank-you messages are off unless this is set.
	ThankYouEnabled bool `mapstructure:"thankYouEnabled,omitempty"`
}
