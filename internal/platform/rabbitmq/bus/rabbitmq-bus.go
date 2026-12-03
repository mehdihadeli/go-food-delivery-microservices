package bus

import (
	"context"
	"fmt"
	"reflect"
	"sync"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/bus"
	consumer2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/consumer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/producer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/configurations"
	consumerConfigurations "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/consumer/configurations"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/consumer/consumercontracts"
	producerConfigurations "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/producer/configurations"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/producer/producercontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/rabbitmqErrors"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	"github.com/samber/lo"
)

type RabbitmqBus interface {
	bus.Bus
	consumerConfigurations.RabbitMQConsumerConnector
}

type rabbitmqBus struct {
	messageTypeConsumers    map[reflect.Type][]consumer2.Consumer
	producer                producer.Producer
	rabbitmqConfiguration   *configurations.RabbitMQConfiguration
	rabbitmqConfigBuilder   configurations.RabbitMQConfigurationBuilder
	logger                  logger.Logger
	consumerFactory         consumercontracts.ConsumerFactory
	producerFactory         producercontracts.ProducerFactory
	isConsumedNotifications []func(message types.IMessage)
	isProducedNotifications []func(message types.IMessage)
}

func NewRabbitmqBus(
	appLogger logger.Logger,
	consumerFactory consumercontracts.ConsumerFactory,
	producerFactory producercontracts.ProducerFactory,
	rabbitmqBuilderFunc configurations.RabbitMQConfigurationBuilderFuc,
) (RabbitmqBus, error) {
	builder := configurations.NewRabbitMQConfigurationBuilder()
	if rabbitmqBuilderFunc != nil {
		rabbitmqBuilderFunc(builder)
	}

	rabbitmqConfiguration := builder.Build()
	rabbitBus := &rabbitmqBus{
		logger:                appLogger,
		rabbitmqConfiguration: rabbitmqConfiguration,
		consumerFactory:       consumerFactory,
		producerFactory:       producerFactory,
		rabbitmqConfigBuilder: builder,
		messageTypeConsumers:  map[reflect.Type][]consumer2.Consumer{},
	}

	producersConfigurationMap := make(
		map[string]*producerConfigurations.RabbitMQProducerConfiguration,
	)

	lo.ForEach(
		rabbitBus.rabbitmqConfiguration.ProducersConfigurations,
		func(config *producerConfigurations.RabbitMQProducerConfiguration, _ int) {
			key := config.ProducerMessageType.String()
			producersConfigurationMap[key] = config
		},
	)

	consumersConfigurationMap := make(
		map[string]*consumerConfigurations.RabbitMQConsumerConfiguration,
	)

	lo.ForEach(
		rabbitBus.rabbitmqConfiguration.ConsumersConfigurations,
		func(config *consumerConfigurations.RabbitMQConsumerConfiguration, _ int) {
			key := config.ConsumerMessageType.String()
			consumersConfigurationMap[key] = config
		},
	)

	for _, consumerConfiguration := range consumersConfigurationMap {
		mqConsumer, err := consumerFactory.CreateConsumer(
			consumerConfiguration,
			// IsConsumed Notification
			func(message types.IMessage) {
				if rabbitBus.isConsumedNotifications != nil {
					for _, notification := range rabbitBus.isConsumedNotifications {
						notification(message)
					}
				}
			},
		)
		if err != nil {
			return nil, err
		}

		rabbitBus.messageTypeConsumers[consumerConfiguration.ConsumerMessageType] = append(
			rabbitBus.messageTypeConsumers[consumerConfiguration.ConsumerMessageType],
			mqConsumer,
		)
	}

	mqProducer, err := producerFactory.CreateProducer(
		producersConfigurationMap,
		// IsProduced Notification
		func(message types.IMessage) {
			if rabbitBus.isProducedNotifications != nil {
				for _, notification := range rabbitBus.isProducedNotifications {
					notification(message)
				}
			}
		},
	)
	if err != nil {
		return nil, err
	}

	rabbitBus.producer = mqProducer

	return rabbitBus, nil
}

func (r *rabbitmqBus) IsConsumed(h func(message types.IMessage)) {
	r.isConsumedNotifications = append(r.isConsumedNotifications, h)
}

func (r *rabbitmqBus) IsProduced(h func(message types.IMessage)) {
	r.isProducedNotifications = append(r.isProducedNotifications, h)
}

// ConnectConsumer Add a new consumer to existing message type consumers. if there is no consumer, will create a new consumer for the message type.
func (r *rabbitmqBus) ConnectConsumer(
	messageType types.IMessage,
	consumer consumer2.Consumer,
) error {
	typeName := utils.GetMessageBaseReflectType(messageType)

	r.messageTypeConsumers[typeName] = append(
		r.messageTypeConsumers[typeName],
		consumer,
	)

	return nil
}

// ConnectRabbitMQConsumer Add a new consumer to existing message type consumers. if there is no consumer, will create a new consumer for the message type.
func (r *rabbitmqBus) ConnectRabbitMQConsumer(
	messageType types.IMessage,
	consumerBuilderFunc consumerConfigurations.RabbitMQConsumerConfigurationBuilderFuc,
) error {
	typeName := utils.GetMessageBaseReflectType(messageType)

	builder := consumerConfigurations.NewRabbitMQConsumerConfigurationBuilder(
		messageType,
	)
	if consumerBuilderFunc != nil {
		consumerBuilderFunc(builder)
	}

	consumerConfig := builder.Build()

	mqConsumer, err := r.consumerFactory.CreateConsumer(
		consumerConfig,
		// IsConsumed Notification
		func(message types.IMessage) {
			if len(r.isConsumedNotifications) > 0 {
				for _, notification := range r.isConsumedNotifications {
					if notification != nil {
						notification(message)
					}
				}
			}
		},
	)
	if err != nil {
		return err
	}

	r.messageTypeConsumers[typeName] = append(
		r.messageTypeConsumers[typeName],
		mqConsumer,
	)

	return nil
}

// ConnectConsumerHandler Add handler to existing consumer. creates new consumer if not exist.
func (r *rabbitmqBus) ConnectConsumerHandler(
	messageType types.IMessage,
	consumerHandler consumer2.Handler,
) error {
	typeName := utils.GetMessageBaseReflectType(messageType)

	consumersForType := r.messageTypeConsumers[typeName]
	// if there is a consumer for a message type, we should add handler to existing consumers
	if consumersForType != nil {
		for _, c := range consumersForType {
			c.ConnectHandler(consumerHandler)
		}

		return nil
	}

	// if there is no consumer for a message type, we should create new one and add handler to the consumer
	return r.createConsumerWithHandler(messageType, typeName, consumerHandler)
}

func (r *rabbitmqBus) createConsumerWithHandler(
	messageType types.IMessage,
	typeName reflect.Type,
	consumerHandler consumer2.Handler,
) error {
	consumerBuilder := consumerConfigurations.NewRabbitMQConsumerConfigurationBuilder(messageType)
	consumerBuilder.WithHandlers(func(builder consumer2.HandlerConfigurationBuilder) {
		builder.AddHandler(consumerHandler)
	})
	consumerConfig := consumerBuilder.Build()

	mqConsumer, err := r.consumerFactory.CreateConsumer(
		consumerConfig,
		// IsConsumed Notification
		func(message types.IMessage) {
			if len(r.isConsumedNotifications) > 0 {
				for _, notification := range r.isConsumedNotifications {
					if notification != nil {
						notification(message)
					}
				}
			}
		},
	)
	if err != nil {
		return err
	}

	r.messageTypeConsumers[typeName] = append(r.messageTypeConsumers[typeName], mqConsumer)

	return nil
}

func (r *rabbitmqBus) Start(ctx context.Context) error {
	r.logger.Infof(
		"rabbitmq is running on host: %s",
		r.consumerFactory.Connection().Raw().LocalAddr().String(),
	)

	for messageType, consumers := range r.messageTypeConsumers {
		name := typeMapper.GetTypeNameByType(messageType)
		r.logger.Info(fmt.Sprintf("consuming message type %s", name))

		for _, rabbitConsumer := range consumers {
			err := rabbitConsumer.Start(ctx)
			r.logger.Info(
				fmt.Sprintf("consumer %s, started", rabbitConsumer.GetName()),
			)

			if errors.Is(err, rabbitmqErrors.ErrDisconnected) {
				r.logger.Info(
					fmt.Sprintf(
						"consumer %s, disconnected with err: %v",
						rabbitConsumer.GetName(),
						err,
					),
				)
				// will process again with reConsume functionality
				continue
			}

			if err != nil {
				return r.stopOnConsumerError(rabbitConsumer, err)
			}
		}
	}

	return nil
}

func (r *rabbitmqBus) stopOnConsumerError(consumer consumer2.Consumer, err error) error {
	r.logger.Error(
		fmt.Sprintf(
			"error in consumer %s, with err: %v",
			consumer.GetName(),
			err,
		),
	)

	if err2 := r.Stop(); err2 != nil {
		return errors.WrapIf(err, err2.Error())
	}

	return err
}

func (r *rabbitmqBus) Stop() error {
	waitGroup := sync.WaitGroup{}

	for _, consumers := range r.messageTypeConsumers {
		for _, c := range consumers {
			waitGroup.Add(1)

			go func(c consumer2.Consumer) {
				defer waitGroup.Done()

				err := c.Stop()
				if err != nil {
					r.logger.Error("error in the unconsuming")
				}
			}(c)
		}
	}

	waitGroup.Wait()

	return nil
}

func (r *rabbitmqBus) PublishMessage(
	ctx context.Context,
	message types.IMessage,
	meta metadata.Metadata,
) error {
	if r.producer == nil {
		r.logger.Fatal("can't find a producer for publishing messages")
	}

	return r.producer.PublishMessage(ctx, message, meta)
}

func (r *rabbitmqBus) PublishMessageWithTopicName(
	ctx context.Context,
	message types.IMessage,
	meta metadata.Metadata,
	topicOrExchangeName string,
) error {
	return r.producer.PublishMessageWithTopicName(
		ctx,
		message,
		meta,
		topicOrExchangeName,
	)
}
