package postgressqlx

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
)

// The config key is kept as "postgresSqlxOptions" so existing configuration files still bind.
const sqlxOptionName = "postgresSqlxOptions"

func optionName() string {
	return sqlxOptionName
}

type SqlxOptions struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	DBName   string `mapstructure:"dbName"`
	SSLMode  bool   `mapstructure:"sslMode"`
	Password string `mapstructure:"password"`
}

func provideConfig(env environment.Environment) (*SqlxOptions, error) {
	return config.BindConfigKey[*SqlxOptions](optionName(), env)
}
