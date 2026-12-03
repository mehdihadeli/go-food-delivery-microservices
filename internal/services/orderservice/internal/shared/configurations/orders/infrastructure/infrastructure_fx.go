package ordersinfrastructure

import (
	"github.com/go-playground/validator"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/elasticsearch"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/health"
	customEcho "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/metrics"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/configurations"
	rabbitmq2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/configurations/rabbitmq"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/orderparams"
	"go.uber.org/fx"
)

// https://pmihaylov.com/shared-components-go-microservices/

var Module = fx.Module(
	"infrastructurefx",
	// Modules
	core.Module(),
	customEcho.Module(),
	grpc.Module(),
	mongodb.Module,
	elasticsearch.Module(),
	eventstroredb.ModuleFunc(
		func(params orderparams.OrderProjectionParams) eventstroredb.ProjectionBuilderFuc {
			return func(builder eventstroredb.ProjectionsBuilder) {
				builder.AddProjections(params.Projections)
			}
		},
	),
	rabbitmq.ModuleFunc(
		func() configurations.RabbitMQConfigurationBuilderFuc {
			return func(builder configurations.RabbitMQConfigurationBuilder) {
				rabbitmq2.ConfigOrdersRabbitMQ(builder)
			}
		},
	),
	health.Module(),
	tracing.Module(),
	metrics.Module(),

	// Other provides
	fx.Provide(validator.New),
)
