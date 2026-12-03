package redis

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
)

type Options struct {
	Host          string `mapstructure:"host"`
	Port          int    `mapstructure:"port"`
	Password      string `mapstructure:"password"`
	Database      int    `mapstructure:"database"`
	PoolSize      int    `mapstructure:"poolSize"`
	EnableTracing bool   `mapstructure:"enableTracing" default:"true"`
}

func provideConfig(env environment.Environment) (*Options, error) {
	// The config key is kept as "redisOptions" so existing configuration files still bind.
	optionName := "redisOptions"

	return config.BindConfigKey[*Options](optionName, env)
}
