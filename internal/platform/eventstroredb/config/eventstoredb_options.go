package config

import (
	"fmt"

	"github.com/iancoleman/strcase"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

// https://developers.eventstore.com/clients/dotnet/21.2/#connect-to-eventstoredb
// https://developers.eventstore.com/clients/http-api/v5
// https://developers.eventstore.com/clients/grpc/
// https://developers.eventstore.com/server/v20.10/networking.html#http-configuration

type EventStoreDbOptions struct {
	Host    string `mapstructure:"host"`
	TCPPort int    `mapstructure:"tcpPort"`
	// HTTP is the primary protocol for EventStoreDB. It is used in gRPC communication and HTTP APIs (management, gossip and diagnostics).
	HTTPPort     int           `mapstructure:"httpPort"`
	Subscription *Subscription `mapstructure:"subscription"`
}

// https://developers.eventstore.com/server/v20.10/networking.html#http-configuration
// https://developers.eventstore.com/clients/grpc/#connection-string

func (e *EventStoreDbOptions) GrpcEndPoint() string {
	return fmt.Sprintf("esdb://%s:%d?tls=false", e.Host, e.HTTPPort)
}

// https://developers.eventstore.com/clients/dotnet/21.2/#connect-to-eventstoredb
// https://developers.eventstore.com/server/v20.10/networking.html#external

func (e *EventStoreDbOptions) TCPEndPoint() string {
	return fmt.Sprintf("tcp://%s:%d?tls=false", e.Host, e.TCPPort)
}

// https://developers.eventstore.com/server/v20.10/networking.html#http-configuration
// https://developers.eventstore.com/clients/http-api/v5

func (e *EventStoreDbOptions) HTTPEndPoint() string {
	return fmt.Sprintf("http://%s:%d", e.Host, e.HTTPPort)
}

type Subscription struct {
	Prefix         []string `mapstructure:"prefix"         validate:"required"`
	SubscriptionID string   `mapstructure:"subscriptionId" validate:"required"`
}

func ProvideConfig(env environment.Environment) (*EventStoreDbOptions, error) {
	optionName := strcase.ToLowerCamel(typeMapper.GetGenericTypeNameByT[EventStoreDbOptions]())

	return config.BindConfigKey[*EventStoreDbOptions](optionName, env)
}
