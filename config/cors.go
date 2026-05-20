package config

type Cors struct {
	AllowOrigins []string `mapstructure:"allow-origins" json:"allowOrigins" yaml:"allow-origins"`
}
