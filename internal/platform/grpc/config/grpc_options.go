package config

import (
	"github.com/iancoleman/strcase"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

type GrpcOptions struct {
	Port        string `mapstructure:"port"        env:"TcpPort"`
	Host        string `mapstructure:"host"        env:"Host"`
	Development bool   `mapstructure:"development" env:"Development"`
	Name        string `mapstructure:"name"        env:"ShortTypeName"`
}

func ProvideConfig(env environment.Environment) (*GrpcOptions, error) {
	optionName := strcase.ToLowerCamel(typeMapper.GetGenericTypeNameByT[GrpcOptions]())

	options, err := config.BindConfigKey[*GrpcOptions](optionName, env)
	if err != nil {
		return nil, err
	}

	// A test configuration may ask for `:0`; the concrete port is decided here
	// so the gRPC client and any test address resolve the same value.
	options.Port, err = config.ResolveEphemeralPort(options.Host, options.Port)
	if err != nil {
		return nil, err
	}

	return options, nil
}
