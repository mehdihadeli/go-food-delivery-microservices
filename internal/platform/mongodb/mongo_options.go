package mongodb

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
)

type MongoOptions struct {
	Host          string `mapstructure:"host"`
	Port          int    `mapstructure:"port"`
	User          string `mapstructure:"user"`
	Password      string `mapstructure:"password"`
	Database      string `mapstructure:"database"`
	UseAuth       bool   `mapstructure:"useAuth"`
	EnableTracing bool   `mapstructure:"enableTracing" default:"true"`
}

func provideConfig(
	env environment.Environment,
) (*MongoOptions, error) {
	// The config key is kept as "mongoDbOptions" so existing configuration files still bind.
	optionName := "mongoDbOptions"

	return config.BindConfigKey[*MongoOptions](optionName, env)
}
