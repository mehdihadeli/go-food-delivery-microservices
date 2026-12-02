package productrabbitmq

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/contracts/productsv1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/consumer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/configurations"
	consumerConfigurations "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/consumer/configurations"
	creatingproductv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/creatingproduct/v1"
	deletingproductv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/deletingproduct/v1"
	updatingproductv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/updatingproduct/v1"

	"github.com/go-playground/validator"
)

// ConfigProductsRabbitMQ binds one consumer to each product event published by
// catalogwriteservice. The event types come from internal/contracts, so the
// producer and the consumer register the same struct: a field rename on either
// side is a compile error here instead of a silently failed cast at runtime.
func ConfigProductsRabbitMQ(
	builder configurations.RabbitMQConfigurationBuilder,
	logger logger.Logger,
	validator *validator.Validate,
	tracer tracing.AppTracer,
) {
	builder.
		AddConsumer(
			productsv1.ProductCreatedV1{},
			func(builder consumerConfigurations.RabbitMQConsumerConfigurationBuilder) {
				builder.WithHandlers(
					func(handlersBuilder consumer.ConsumerHandlerConfigurationBuilder) {
						handlersBuilder.AddHandler(
							creatingproductv1.NewProductCreatedConsumer(
								logger,
								validator,
								tracer,
							),
						)
					},
				)
			}).
		AddConsumer(
			productsv1.ProductDeletedV1{},
			func(builder consumerConfigurations.RabbitMQConsumerConfigurationBuilder) {
				builder.WithHandlers(
					func(handlersBuilder consumer.ConsumerHandlerConfigurationBuilder) {
						handlersBuilder.AddHandler(
							deletingproductv1.NewProductDeletedConsumer(
								logger,
								validator,
								tracer,
							),
						)
					},
				)
			}).
		AddConsumer(
			productsv1.ProductUpdatedV1{},
			func(builder consumerConfigurations.RabbitMQConsumerConfigurationBuilder) {
				builder.WithHandlers(
					func(handlersBuilder consumer.ConsumerHandlerConfigurationBuilder) {
						handlersBuilder.AddHandler(
							updatingproductv1.NewProductUpdatedConsumer(
								logger,
								validator,
								tracer,
							),
						)
					},
				)
			})
}
