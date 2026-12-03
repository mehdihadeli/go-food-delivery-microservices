package catalogs

import (
	"fmt"

	appconfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products"
	catalogsinfrastructure "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/configurations/catalogs/infrastructure"
	sharedcontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/contracts"
	"go.opentelemetry.io/otel/metric"
	"go.uber.org/fx"
)

// https://pmihaylov.com/shared-components-go-microservices/
func ServiceModule() fx.Option {
	return fx.Module(
		"catalogsfx",
		// Shared Modules
		appconfig.Module(),
		catalogsinfrastructure.Module(),

		// Features Modules
		products.Module(),

		// Other provides
		fx.Provide(provideCatalogsMetrics),
	)
}

// ref: https://github.com/open-telemetry/opentelemetry-go/blob/main/example/prometheus/main.go
func provideCatalogsMetrics(
	cfg *appconfig.Config,
	meter metric.Meter,
) (*sharedcontracts.CatalogsMetrics, error) {
	if meter == nil {
		return nil, nil
	}

	appOptions := cfg.AppOptions

	var err error

	newCounter := func(name, description string) metric.Float64Counter {
		if err != nil {
			return nil
		}

		var counter metric.Float64Counter

		counter, err = meter.Float64Counter(
			fmt.Sprintf("%s_%s", appOptions.ServiceName, name),
			metric.WithDescription(description),
		)

		return counter
	}

	metrics := &sharedcontracts.CatalogsMetrics{
		CreateProductGrpcRequests: newCounter(
			"create_product_grpc_requests_total",
			"The total number of create product grpc requests",
		),
		UpdateProductGrpcRequests: newCounter(
			"update_product_grpc_requests_total",
			"The total number of update product grpc requests",
		),
		DeleteProductGrpcRequests: newCounter(
			"delete_product_grpc_requests_total",
			"The total number of delete product grpc requests",
		),
		GetProductByIDGrpcRequests: newCounter(
			"get_product_by_id_grpc_requests_total",
			"The total number of get product by id grpc requests",
		),
		SearchProductGrpcRequests: newCounter(
			"search_product_grpc_requests_total",
			"The total number of search product grpc requests",
		),
		CreateProductRabbitMQMessages: newCounter(
			"create_product_rabbitmq_messages_total",
			"The total number of create product rabbirmq messages",
		),
		UpdateProductRabbitMQMessages: newCounter(
			"update_product_rabbitmq_messages_total",
			"The total number of update product rabbirmq messages",
		),
		DeleteProductRabbitMQMessages: newCounter(
			"delete_product_rabbitmq_messages_total",
			"The total number of delete product rabbirmq messages",
		),
		SuccessRabbitMQMessages: newCounter(
			"search_product_rabbitmq_messages_total",
			"The total number of success rabbitmq processed messages",
		),
		ErrorRabbitMQMessages: newCounter(
			"error_rabbitmq_processed_messages_total",
			"The total number of error rabbitmq processed messages",
		),
	}

	if err != nil {
		return nil, err
	}

	return metrics, nil
}
