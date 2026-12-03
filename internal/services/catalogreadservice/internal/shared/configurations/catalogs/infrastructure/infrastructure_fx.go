package catalogsinfrastructure

import (
	"github.com/go-playground/validator"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/health"
	customEcho "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/metrics"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/configurations"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/redis"
	rabbitmq2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/configurations/rabbitmq"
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
		mongodb.Module,
		redis.Module,
		rabbitmq.ModuleFunc(
			func(v *validator.Validate, l logger.Logger, tracer tracing.AppTracer) configurations.RabbitMQConfigurationBuilderFuc {
				return func(builder configurations.RabbitMQConfigurationBuilder) {
					rabbitmq2.ConfigProductsRabbitMQ(builder, l, v, tracer)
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
