package config

import (
	"fmt"
	"net/url"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
)

type EchoHTTPOptions struct {
	Port                string   `mapstructure:"port"                validate:"required" env:"TcpPort"`
	Development         bool     `mapstructure:"development"                             env:"Development"`
	BasePath            string   `mapstructure:"basePath"            validate:"required" env:"BasePath"`
	DebugErrorsResponse bool     `mapstructure:"debugErrorsResponse"                     env:"DebugErrorsResponse"`
	IgnoreLogUrls       []string `mapstructure:"ignoreLogUrls"`
	Timeout             int      `mapstructure:"timeout"                                 env:"Timeout"`
	Host                string   `mapstructure:"host"                                    env:"Host"`
	Name                string   `mapstructure:"name"                                    env:"ShortTypeName"`
}

func (c *EchoHTTPOptions) Address() string {
	return fmt.Sprintf("%s%s", c.Host, c.Port)
}

func (c *EchoHTTPOptions) BasePathAddress() string {
	path, err := url.JoinPath(c.Address(), c.BasePath)
	if err != nil {
		return ""
	}

	return path
}

func ProvideConfig(env environment.Environment) (*EchoHTTPOptions, error) {
	// The config key is kept as "echoHttpOptions" so existing configuration files still bind.
	optionName := "echoHttpOptions"

	options, err := config.BindConfigKey[*EchoHTTPOptions](optionName, env)
	if err != nil {
		return nil, err
	}

	// A test configuration may ask for `:0`; the concrete port is decided here
	// so route registration and any test address resolve the same value.
	options.Port, err = config.ResolveEphemeralPort(options.Host, options.Port)
	if err != nil {
		return nil, err
	}

	return options, nil
}
