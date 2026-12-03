package postgres

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
)

// The config key is kept as "postgresPgxOptions" so existing configuration files still bind.
const pgxOptionName = "postgresPgxOptions"

func optionName() string {
	return pgxOptionName
}

type PgxOptions struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	DBName   string `mapstructure:"dbName"`
	SSLMode  bool   `mapstructure:"sslMode"`
	Password string `mapstructure:"password"`
	LogLevel int    `mapstructure:"logLevel"`
}

func provideConfig(env environment.Environment) (*PgxOptions, error) {
	return config.BindConfigKey[*PgxOptions](optionName(), env)
}
