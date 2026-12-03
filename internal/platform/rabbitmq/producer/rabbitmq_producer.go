package producer

import (
	"context"
	"time"

	"emperror.dev/errors"
	messageHeader "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/messageheader"
	producer3 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/otel/tracing/producer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/producer"
	types2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/serializer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/producer/configurations"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/types"
	"github.com/rabbitmq/amqp091-go"
	uuid "github.com/satori/go.uuid"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
)

type rabbitMQProducer struct {
	logger                  logger.Logger
	rabbitmqOptions         *config.RabbitmqOptions
	connection              types.IConnection
	messageSerializer       serializer.MessageSerializer
	producersConfigurations map[string]*configurations.RabbitMQProducerConfiguration
	isProducedNotifications []func(message types2.IMessage)
}

func NewRabbitMQProducer(
	cfg *config.RabbitmqOptions,
	connection types.IConnection,
	rabbitmqProducersConfiguration map[string]*configurations.RabbitMQProducerConfiguration,
	appLogger logger.Logger,
	eventSerializer serializer.MessageSerializer,
	isProducedNotifications ...func(message types2.IMessage),
) (producer.Producer, error) {
	p := &rabbitMQProducer{
		logger:                  appLogger,
		rabbitmqOptions:         cfg,
		connection:              connection,
		messageSerializer:       eventSerializer,
		producersConfigurations: rabbitmqProducersConfiguration,
	}

	p.isProducedNotifications = isProducedNotifications

	return p, nil
}

func (r *rabbitMQProducer) IsProduced(h func(message types2.IMessage)) {
	r.isProducedNotifications = append(r.isProducedNotifications, h)
}

func (r *rabbitMQProducer) PublishMessage(
	ctx context.Context,
	message types2.IMessage,
	meta metadata.Metadata,
) error {
	return r.PublishMessageWithTopicName(ctx, message, meta, "")
}

func (r *rabbitMQProducer) getProducerConfigurationByMessage(
	message types2.IMessage,
) *configurations.RabbitMQProducerConfiguration {
	messageType := utils.GetMessageBaseReflectType(message)

	return r.producersConfigurations[messageType.String()]
}

func (r *rabbitMQProducer) PublishMessageWithTopicName(
	ctx context.Context,
	message types2.IMessage,
	meta metadata.Metadata,
	topicOrExchangeName string,
) error {
	producerConfiguration := r.getProducerConfigurationByMessage(message)

	if producerConfiguration == nil {
		producerConfiguration = configurations.NewDefaultRabbitMQProducerConfiguration(
			message,
		)
	}

	exchange, routingKey := r.resolveExchangeAndRoutingKey(message, producerConfiguration, topicOrExchangeName)

	meta = r.getMetadata(message, meta)

	producerOptions := &producer3.TracingOptions{
		MessagingSystem: "rabbitmq",
		DestinationKind: "exchange",
		Destination:     exchange,
		OtherAttributes: []attribute.KeyValue{
			semconv.MessagingRabbitmqDestinationRoutingKey(routingKey),
		},
	}

	serializedObj, err := r.messageSerializer.Serialize(message)
	if err != nil {
		return err
	}

	ctx, beforeProduceSpan, err := producer3.StartProducerSpan(
		ctx,
		message,
		&meta,
		string(serializedObj.Data),
		producerOptions,
	)
	if err != nil {
		return err
	}

	// https://github.com/rabbitmq/rabbitmq-tutorials/blob/master/go/publisher_confirms.go
	if r.connection == nil {
		return producer3.FinishProducerSpan(
			beforeProduceSpan,
			errors.New("connection is nil"),
		)
	}

	if r.connection.IsClosed() {
		return producer3.FinishProducerSpan(
			beforeProduceSpan,
			errors.New("connection is closed, wait for connection alive"),
		)
	}

	// create a unique channel on the connection and in the end close the channel
	channel, err := r.connection.Channel()
	if err != nil {
		return producer3.FinishProducerSpan(beforeProduceSpan, err)
	}
	defer channel.Close()

	err = r.ensureExchange(producerConfiguration, channel, exchange)
	if err != nil {
		return producer3.FinishProducerSpan(beforeProduceSpan, err)
	}

	if err := channel.Confirm(false); err != nil {
		return producer3.FinishProducerSpan(beforeProduceSpan, err)
	}

	confirms := make(chan amqp091.Confirmation)
	channel.NotifyPublish(confirms)

	props := amqp091.Publishing{
		CorrelationId:   messageHeader.GetCorrelationID(meta),
		MessageId:       message.GeMessageID(),
		Timestamp:       time.Now(),
		Headers:         metadata.ToMap(meta),
		Type:            message.GetMessageTypeName(), // typeMapper.GetTypeName(message) - just message type name not full type name because in other side package name for type could be different
		ContentType:     serializedObj.ContentType,
		Body:            serializedObj.Data,
		DeliveryMode:    producerConfiguration.DeliveryMode,
		Expiration:      producerConfiguration.Expiration,
		AppId:           producerConfiguration.AppID,
		Priority:        producerConfiguration.Priority,
		ReplyTo:         producerConfiguration.ReplyTo,
		ContentEncoding: producerConfiguration.ContentEncoding,
	}

	err = r.publishAndWaitForConfirm(ctx, channel, exchange, routingKey, &props, confirms)
	if err != nil {
		return producer3.FinishProducerSpan(beforeProduceSpan, err)
	}

	r.notifyProduced(message)

	return producer3.FinishProducerSpan(beforeProduceSpan, nil)
}

func (r *rabbitMQProducer) resolveExchangeAndRoutingKey(
	message types2.IMessage,
	producerConfiguration *configurations.RabbitMQProducerConfiguration,
	topicOrExchangeName string,
) (exchange, routingKey string) {
	switch {
	case topicOrExchangeName != "":
		exchange = topicOrExchangeName
	case producerConfiguration != nil && producerConfiguration.ExchangeOptions.Name != "":
		exchange = producerConfiguration.ExchangeOptions.Name
	default:
		exchange = utils.GetTopicOrExchangeName(message)
	}

	if producerConfiguration != nil && producerConfiguration.RoutingKey != "" {
		routingKey = producerConfiguration.RoutingKey
	} else {
		routingKey = utils.GetRoutingKey(message)
	}

	return exchange, routingKey
}

func (r *rabbitMQProducer) publishAndWaitForConfirm(
	ctx context.Context,
	channel *amqp091.Channel,
	exchange string,
	routingKey string,
	props *amqp091.Publishing,
	confirms <-chan amqp091.Confirmation,
) error {
	err := channel.PublishWithContext(
		ctx,
		exchange,
		routingKey,
		true,
		false,
		*props,
	)
	if err != nil {
		return err
	}

	if confirmed := <-confirms; !confirmed.Ack {
		return errors.New("ack not confirmed")
	}

	return nil
}

func (r *rabbitMQProducer) notifyProduced(message types2.IMessage) {
	for _, notification := range r.isProducedNotifications {
		if notification != nil {
			notification(message)
		}
	}
}

func (r *rabbitMQProducer) getMetadata(
	message types2.IMessage,
	meta metadata.Metadata,
) metadata.Metadata {
	meta = metadata.FromMetadata(meta)

	// just message type name not full type name because in other side package name for type could be different
	messageHeader.SetMessageType(meta, message.GetMessageTypeName())
	messageHeader.SetMessageContentType(meta, r.messageSerializer.ContentType())

	if messageHeader.GetMessageID(meta) == "" {
		messageHeader.SetMessageID(meta, message.GeMessageID())
	}

	if messageHeader.GetMessageCreated(meta).Equal(time.Time{}) {
		messageHeader.SetMessageCreated(meta, message.GetCreated())
	}

	if messageHeader.GetCorrelationID(meta) == "" {
		cid := uuid.NewV4().String()
		messageHeader.SetCorrelationID(meta, cid)
	}

	messageHeader.SetMessageName(meta, utils.GetMessageName(message))

	return meta
}

func (r *rabbitMQProducer) ensureExchange(
	producersConfigurations *configurations.RabbitMQProducerConfiguration,
	channel *amqp091.Channel,
	exchangeName string,
) error {
	err := channel.ExchangeDeclare(
		exchangeName,
		string(producersConfigurations.ExchangeOptions.Type),
		producersConfigurations.ExchangeOptions.Durable,
		producersConfigurations.ExchangeOptions.AutoDelete,
		false,
		false,
		producersConfigurations.ExchangeOptions.Args,
	)
	if err != nil {
		return err
	}

	return nil
}
