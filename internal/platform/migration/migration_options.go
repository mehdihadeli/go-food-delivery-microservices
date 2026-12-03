package migration

import (
	"github.com/iancoleman/strcase"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

type CommandType string

const (
	Up   CommandType = "up"
	Down CommandType = "down"
)

type Options struct {
	Host          string `mapstructure:"host"`
	Port          int    `mapstructure:"port"`
	User          string `mapstructure:"user"`
	DBName        string `mapstructure:"dbName"`
	SSLMode       bool   `mapstructure:"sslMode"`
	Password      string `mapstructure:"password"`
	VersionTable  string `mapstructure:"versionTable"`
	MigrationsDir string `mapstructure:"migrationsDir"`
	SkipMigration bool   `mapstructure:"skipMigration"`
}

func ProvideConfig(env environment.Environment) (*Options, error) {
	optionName := strcase.ToLowerCamel(typeMapper.GetGenericTypeNameByT[Options]())

	return config.BindConfigKey[*Options](optionName, env)
}
