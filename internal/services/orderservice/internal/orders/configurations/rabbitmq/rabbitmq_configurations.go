package orderrabbitmq

import (
	rabbitmqConfigurations "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/configurations"
	producerConfigurations "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/producer/configurations"
	creatingorderintegrationevents "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1/integrationevents"
)

func ConfigOrdersRabbitMQ(builder rabbitmqConfigurations.RabbitMQConfigurationBuilder) {
	// add custom message type mappings
	// utils.RegisterCustomMessageTypesToRegistrty(map[string]types.IMessage{"orderCreatedV1": &OrderCreatedV1{}})
	builder.AddProducer(
		creatingorderintegrationevents.OrderCreatedV1{},
		func(builder producerConfigurations.RabbitMQProducerConfigurationBuilder) {
		})
}
