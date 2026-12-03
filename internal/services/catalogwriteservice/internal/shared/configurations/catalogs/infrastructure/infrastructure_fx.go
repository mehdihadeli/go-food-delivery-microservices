package catalogsinfrastructure

import (
	"github.com/go-playground/validator"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/health"
	customEcho "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/migration/goose"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/metrics"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresmessaging"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/configurations"
	rabbitmq2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/configurations/rabbitmq"
	"go.uber.org/fx"
)

// https://pmihaylov.com/shared-components-go-microservices/

func Module() fx.Option {
	return fx.Module(
		"infrastructurefx",
		// Modules
		core.Module(),
		customEcho.Module(),
		grpc.Module(),
		postgresgorm.Module(),
		postgresmessaging.Module(),
		goose.Module(),
		rabbitmq.ModuleFunc(
			func() configurations.RabbitMQConfigurationBuilderFuc {
				return func(builder configurations.RabbitMQConfigurationBuilder) {
					rabbitmq2.ConfigProductsRabbitMQ(builder)
				}
			},
		),
		health.Module(),
		tracing.Module(),
		metrics.Module(),

		// Other provides
		fx.Provide(validator.New),
	)
}
