package catalogs

import (
	"fmt"

	appconfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/configurations/catalogs/infrastructure"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/contracts"

	"go.opentelemetry.io/otel/metric"
	api "go.opentelemetry.io/otel/metric"
	"go.uber.org/fx"
)

// https://pmihaylov.com/shared-components-go-microservices/
var CatalogsServiceModule = fx.Module(
	"catalogsfx",
	// Shared Modules
	appconfig.Module,
	catalogsinfrastructure.Module,

	// Features Modules
	products.Module,

	// Other provides
	fx.Provide(provideCatalogsMetrics),
)

// ref: https://github.com/open-telemetry/opentelemetry-go/blob/main/example/prometheus/main.go
func provideCatalogsMetrics(
	cfg *appconfig.Config,
	meter metric.Meter,
) (*sharedcontracts.CatalogsMetrics, error) {
	if meter == nil {
		return nil, nil
	}

	if meter == nil {
		return nil, nil
	}
	appOptions := cfg.AppOptions
	createProductGrpcRequests, err := meter.Float64Counter(
		fmt.Sprintf("%s_create_product_grpc_requests_total", appOptions.ServiceName),
		api.WithDescription("The total number of create product grpc requests"),
	)
	if err != nil {
		return nil, err
	}

	updateProductGrpcRequests, err := meter.Float64Counter(
		fmt.Sprintf("%s_update_product_grpc_requests_total", appOptions.ServiceName),
		api.WithDescription("The total number of update product grpc requests"),
	)
	if err != nil {
		return nil, err
	}

	deleteProductGrpcRequests, err := meter.Float64Counter(
		fmt.Sprintf("%s_delete_product_grpc_requests_total", appOptions.ServiceName),
		api.WithDescription("The total number of delete product grpc requests"),
	)
	if err != nil {
		return nil, err
	}

	getProductByIdGrpcRequests, err := meter.Float64Counter(
		fmt.Sprintf("%s_get_product_by_id_grpc_requests_total", appOptions.ServiceName),
		api.WithDescription("The total number of get product by id grpc requests"),
	)
	if err != nil {
		return nil, err
	}

	searchProductGrpcRequests, err := meter.Float64Counter(
		fmt.Sprintf("%s_search_product_grpc_requests_total", appOptions.ServiceName),
		api.WithDescription("The total number of search product grpc requests"),
	)
	if err != nil {
		return nil, err
	}

	createProductRabbitMQMessages, err := meter.Float64Counter(
		fmt.Sprintf("%s_create_product_rabbitmq_messages_total", appOptions.ServiceName),
		api.WithDescription("The total number of create product rabbirmq messages"),
	)
	if err != nil {
		return nil, err
	}

	updateProductRabbitMQMessages, err := meter.Float64Counter(
		fmt.Sprintf("%s_update_product_rabbitmq_messages_total", appOptions.ServiceName),
		api.WithDescription("The total number of update product rabbirmq messages"),
	)
	if err != nil {
		return nil, err
	}

	deleteProductRabbitMQMessages, err := meter.Float64Counter(
		fmt.Sprintf("%s_delete_product_rabbitmq_messages_total", appOptions.ServiceName),
		api.WithDescription("The total number of delete product rabbirmq messages"),
	)
	if err != nil {
		return nil, err
	}

	successRabbitMQMessages, err := meter.Float64Counter(
		fmt.Sprintf("%s_search_product_rabbitmq_messages_total", appOptions.ServiceName),
		api.WithDescription("The total number of success rabbitmq processed messages"),
	)
	if err != nil {
		return nil, err
	}

	errorRabbitMQMessages, err := meter.Float64Counter(
		fmt.Sprintf("%s_error_rabbitmq_processed_messages_total", appOptions.ServiceName),
		api.WithDescription("The total number of error rabbitmq processed messages"),
	)
	if err != nil {
		return nil, err
	}

	return &sharedcontracts.CatalogsMetrics{
		CreateProductRabbitMQMessages: createProductRabbitMQMessages,
		GetProductByIdGrpcRequests:    getProductByIdGrpcRequests,
		CreateProductGrpcRequests:     createProductGrpcRequests,
		DeleteProductRabbitMQMessages: deleteProductRabbitMQMessages,
		DeleteProductGrpcRequests:     deleteProductGrpcRequests,
		ErrorRabbitMQMessages:         errorRabbitMQMessages,
		SearchProductGrpcRequests:     searchProductGrpcRequests,
		SuccessRabbitMQMessages:       successRabbitMQMessages,
		UpdateProductRabbitMQMessages: updateProductRabbitMQMessages,
		UpdateProductGrpcRequests:     updateProductGrpcRequests,
	}, nil
}
