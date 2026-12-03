package catalogs

import (
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products"
	catalogsinfrastructure "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/configurations/catalogs/infrastructure"
	sharedcontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/data"
	"go.opentelemetry.io/otel/metric"
	"go.uber.org/fx"
)

// https://pmihaylov.com/shared-components-go-microservices/
func ServiceModule() fx.Option {
	return fx.Module(
		"catalogsfx",
		// Shared Modules
		config.Module(),
		catalogsinfrastructure.Module(),
		data.Module(),

		// Features Modules
		products.Module(),

		// Other provides
		fx.Provide(provideCatalogsMetrics),
	)
}

// ref: https://github.com/open-telemetry/opentelemetry-go/blob/main/example/prometheus/main.go
func provideCatalogsMetrics(
	cfg *config.AppOptions,
	meter metric.Meter,
) (*sharedcontracts.CatalogsMetrics, error) {
	if meter == nil {
		return nil, nil
	}

	catalogsMetrics := &sharedcontracts.CatalogsMetrics{}

	counters := []struct {
		target      *metric.Float64Counter
		name        string
		description string
	}{
		{
			&catalogsMetrics.CreateProductGrpcRequests,
			"create_product_grpc_requests_total",
			"The total number of create product grpc requests",
		},
		{
			&catalogsMetrics.UpdateProductGrpcRequests,
			"update_product_grpc_requests_total",
			"The total number of update product grpc requests",
		},
		{
			&catalogsMetrics.DeleteProductGrpcRequests,
			"delete_product_grpc_requests_total",
			"The total number of delete product grpc requests",
		},
		{
			&catalogsMetrics.GetProductByIDGrpcRequests,
			"get_product_by_id_grpc_requests_total",
			"The total number of get product by id grpc requests",
		},
		{
			&catalogsMetrics.SearchProductGrpcRequests,
			"search_product_grpc_requests_total",
			"The total number of search product grpc requests",
		},
		{
			&catalogsMetrics.CreateProductRabbitMQMessages,
			"create_product_rabbitmq_messages_total",
			"The total number of create product rabbirmq messages",
		},
		{
			&catalogsMetrics.UpdateProductRabbitMQMessages,
			"update_product_rabbitmq_messages_total",
			"The total number of update product rabbirmq messages",
		},
		{
			&catalogsMetrics.DeleteProductRabbitMQMessages,
			"delete_product_rabbitmq_messages_total",
			"The total number of delete product rabbirmq messages",
		},
		{
			&catalogsMetrics.SuccessRabbitMQMessages,
			"search_product_rabbitmq_messages_total",
			"The total number of success rabbitmq processed messages",
		},
		{
			&catalogsMetrics.ErrorRabbitMQMessages,
			"error_rabbitmq_processed_messages_total",
			"The total number of error rabbitmq processed messages",
		},
	}

	for _, c := range counters {
		counter, err := meter.Float64Counter(
			fmt.Sprintf("%s_%s", cfg.ServiceName, c.name),
			metric.WithDescription(c.description),
		)
		if err != nil {
			return nil, err
		}

		*c.target = counter
	}

	return catalogsMetrics, nil
}
