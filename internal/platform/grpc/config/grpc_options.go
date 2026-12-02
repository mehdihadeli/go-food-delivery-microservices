package config

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"

	"github.com/iancoleman/strcase"
)

var optionName = strcase.ToLowerCamel(typeMapper.GetGenericTypeNameByT[GrpcOptions]())

type GrpcOptions struct {
	Port        string `mapstructure:"port"        env:"TcpPort"`
	Host        string `mapstructure:"host"        env:"Host"`
	Development bool   `mapstructure:"development" env:"Development"`
	Name        string `mapstructure:"name"        env:"ShortTypeName"`
}

func ProvideConfig(environment environment.Environment) (*GrpcOptions, error) {
	options, err := config.BindConfigKey[*GrpcOptions](optionName, environment)
	if err != nil {
		return nil, err
	}

	// A test configuration may ask for `:0`; the concrete port is decided here
	// so the gRPC client and any test address resolve the same value.
	options.Port, err = config.ResolveEphemeralPort(options.Port)
	if err != nil {
		return nil, err
	}

	return options, nil
}
