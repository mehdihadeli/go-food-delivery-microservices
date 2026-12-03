package consumer

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"emperror.dev/errors"
	"github.com/ahmetb/go-linq/v3"
	"github.com/avast/retry-go"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/consumer"
	consumertracing "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/otel/tracing/consumer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/pipeline"
	messagingTypes "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/serializer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/consumer/configurations"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/rabbitmqErrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/types"
	errorutils "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils/errorutils"
	"github.com/rabbitmq/amqp091-go"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
)

const (
	retryAttempts   = 3
	retryDelay      = 300 * time.Millisecond
	contentTypeJSON = "application/json"
)

func defaultRetryOptions(ctx context.Context) []retry.Option {
	return []retry.Option{
		retry.Attempts(retryAttempts),
		retry.Delay(retryDelay),
		retry.DelayType(retry.BackOffDelay),
		retry.Context(ctx),
	}
}

type rabbitMQConsumer struct {
	rabbitmqConsumerOptions *configurations.RabbitMQConsumerConfiguration
	connection              types.IConnection
	channel                 *amqp091.Channel
	deliveryRoutines        chan struct{} // chan should init before using channel
	messageSerializer       serializer.MessageSerializer
	logger                  logger.Logger
	rabbitmqOptions         *config.RabbitmqOptions
	ErrChan                 chan error
	handlers                []consumer.Handler
	pipelines               []pipeline.ConsumerPipeline
	isConsumedNotifications []func(message messagingTypes.IMessage)
}

// NewRabbitMQConsumer create a new generic RabbitMQ consumer.
func NewRabbitMQConsumer(
	rabbitmqOptions *config.RabbitmqOptions,
	connection types.IConnection,
	consumerConfiguration *configurations.RabbitMQConsumerConfiguration,
	messageSerializer serializer.MessageSerializer,
	appLogger logger.Logger,
	isConsumedNotifications ...func(message messagingTypes.IMessage),
) (consumer.Consumer, error) {
	if consumerConfiguration == nil {
		return nil, errors.New("consumer configuration is required")
	}

	if consumerConfiguration.ConsumerMessageType == nil {
		return nil, errors.New(
			"consumer ConsumerMessageType property is required",
		)
	}

	deliveryRoutines := make(
		chan struct{},
		consumerConfiguration.ConcurrencyLimit,
	)
	cons := &rabbitMQConsumer{
		messageSerializer:       messageSerializer,
		rabbitmqOptions:         rabbitmqOptions,
		logger:                  appLogger,
		rabbitmqConsumerOptions: consumerConfiguration,
		deliveryRoutines:        deliveryRoutines,
		ErrChan:                 make(chan error),
		connection:              connection,
		handlers:                consumerConfiguration.Handlers,
		pipelines:               consumerConfiguration.Pipelines,
	}

	cons.isConsumedNotifications = isConsumedNotifications

	return cons, nil
}

func (r *rabbitMQConsumer) IsConsumed(h func(message messagingTypes.IMessage)) {
	r.isConsumedNotifications = append(r.isConsumedNotifications, h)
}

func (r *rabbitMQConsumer) Start(ctx context.Context) error {
	// https://github.com/rabbitmq/rabbitmq-tutorials/blob/master/go/receive.go
	if r.connection == nil {
		return errors.New("connection is nil")
	}

	exchange, queue, routingKey := r.resolveNames()

	r.reConsumeOnDropConnection(ctx)

	// get a new channel on the connection - channel is unique for each consumer
	ch, err := r.connection.Channel()
	if err != nil {
		return rabbitmqErrors.ErrDisconnected
	}

	r.channel = ch

	// The prefetch count tells the Rabbit connection how many messages to retrieve from the server per request.
	prefetchCount := r.rabbitmqConsumerOptions.ConcurrencyLimit * r.rabbitmqConsumerOptions.PrefetchCount
	if err := r.channel.Qos(prefetchCount, 0, false); err != nil {
		return err
	}

	if err := r.declareTopology(exchange, queue, routingKey); err != nil {
		return err
	}

	msgs, err := r.channel.Consume(
		queue,
		r.rabbitmqConsumerOptions.ConsumerID,
		r.rabbitmqConsumerOptions.AutoAck, // When autoAck (also known as noAck) is true, the server will acknowledge deliveries to this consumer prior to writing the delivery to the network. When autoAck is true, the consumer should not call Delivery.Ack.
		r.rabbitmqConsumerOptions.QueueOptions.Exclusive,
		r.rabbitmqConsumerOptions.NoLocal,
		r.rabbitmqConsumerOptions.NoWait,
		nil,
	)
	if err != nil {
		return err
	}

	// This channel will receive a notification when a channel closed event happens.
	// https://github.com/streadway/amqp/blob/v1.0.0/channel.go#L447
	// https://github.com/rabbitmq/amqp091-go/blob/main/example_client_test.go#L75
	chClosedCh := make(chan *amqp091.Error, 1)
	ch.NotifyClose(chClosedCh)

	// https://blog.boot.dev/golang/connecting-to-rabbitmq-in-golang/
	// https://levelup.gitconnected.com/connecting-a-service-in-golang-to-a-rabbitmq-server-835294d8c914
	// https://www.ribice.ba/golang-rabbitmq-client/
	// https://medium.com/@dhanushgopinath/automatically-recovering-rabbitmq-connections-in-go-applications-7795a605ca59
	// https://github.com/rabbitmq/amqp091-go/blob/main/_examples/pubsub/pubsub.go
	r.startWorkers(ctx, ch, msgs, chClosedCh)

	return nil
}

func (r *rabbitMQConsumer) resolveNames() (exchange, queue, routingKey string) {
	exchange = r.rabbitmqConsumerOptions.ExchangeOptions.Name
	if exchange == "" {
		exchange = utils.GetTopicOrExchangeNameFromType(r.rabbitmqConsumerOptions.ConsumerMessageType)
	}

	routingKey = r.rabbitmqConsumerOptions.BindingOptions.RoutingKey
	if routingKey == "" {
		routingKey = utils.GetRoutingKeyFromType(r.rabbitmqConsumerOptions.ConsumerMessageType)
	}

	queue = r.rabbitmqConsumerOptions.QueueOptions.Name
	if queue == "" {
		queue = utils.GetQueueNameFromType(r.rabbitmqConsumerOptions.ConsumerMessageType)
	}

	return exchange, queue, routingKey
}

func (r *rabbitMQConsumer) declareTopology(exchange, queue, routingKey string) error {
	err := r.channel.ExchangeDeclare(
		exchange,
		string(r.rabbitmqConsumerOptions.ExchangeOptions.Type),
		r.rabbitmqConsumerOptions.ExchangeOptions.Durable,
		r.rabbitmqConsumerOptions.ExchangeOptions.AutoDelete,
		false,
		r.rabbitmqConsumerOptions.NoWait,
		r.rabbitmqConsumerOptions.ExchangeOptions.Args)
	if err != nil {
		return err
	}

	_, err = r.channel.QueueDeclare(
		queue,
		r.rabbitmqConsumerOptions.QueueOptions.Durable,
		r.rabbitmqConsumerOptions.QueueOptions.AutoDelete,
		r.rabbitmqConsumerOptions.QueueOptions.Exclusive,
		r.rabbitmqConsumerOptions.NoWait,
		r.rabbitmqConsumerOptions.QueueOptions.Args)
	if err != nil {
		return err
	}

	return r.channel.QueueBind(
		queue,
		routingKey,
		exchange,
		r.rabbitmqConsumerOptions.NoWait,
		r.rabbitmqConsumerOptions.BindingOptions.Args)
}

func (r *rabbitMQConsumer) startWorkers(
	ctx context.Context,
	ch *amqp091.Channel,
	msgs <-chan amqp091.Delivery,
	chClosedCh chan *amqp091.Error,
) {
	worker := func() {
		for {
			select {
			case <-ctx.Done():
				r.logger.Info("shutting down consumer")

				return
			case amqErr := <-chClosedCh:
				// This case handles the event of closed channel e.g. abnormal shutdown
				r.logger.Errorf("AMQP Channel closed due to: %s", amqErr)

				// Re-set channel to receive notifications
				chClosedCh = make(chan *amqp091.Error, 1)
				ch.NotifyClose(chClosedCh)
			case msg, ok := <-msgs:
				if !ok {
					r.logger.Info("consumer connection dropped")

					return
				}

				// handle received message and remove message form queue with a manual ack
				r.handleReceived(ctx, &msg)
			}
		}
	}

	for i := 0; i < r.rabbitmqConsumerOptions.ConcurrencyLimit; i++ {
		r.logger.Infof("Processing messages on thread %d", i)

		go worker()
	}
}

func (r *rabbitMQConsumer) Stop() error {
	defer func() {
		if r.channel != nil && !r.channel.IsClosed() {
			if err := r.channel.Cancel(r.rabbitmqConsumerOptions.ConsumerID, false); err != nil {
				r.logger.Errorf("error canceling rabbitmq consumer: %v", err)
			}

			if err := r.channel.Close(); err != nil {
				r.logger.Errorf("error closing rabbitmq channel: %v", err)
			}
		}
	}()

	done := make(chan struct{}, 1)

	go func() {
		for {
			if len(r.deliveryRoutines) == 0 {
				done <- struct{}{}
			}
		}
	}()

	<-done

	return nil
}

func (r *rabbitMQConsumer) ConnectHandler(handler consumer.Handler) {
	r.handlers = append(r.handlers, handler)
}

func (r *rabbitMQConsumer) GetName() string {
	return r.rabbitmqConsumerOptions.Name
}

func (r *rabbitMQConsumer) reConsumeOnDropConnection(ctx context.Context) {
	go func() {
		defer errorutils.HandlePanic()

		for {
			reconnect := <-r.connection.ReconnectedChannel()
			if !reflect.ValueOf(reconnect).IsValid() {
				continue
			}

			r.logger.Info("reconsume_on_drop_connection started")

			err := r.Start(ctx)
			if err != nil {
				r.logger.Error(
					"reconsume_on_drop_connection finished with error: %v",
					err,
				)

				continue
			}

			r.logger.Info(
				"reconsume_on_drop_connection finished successfully",
			)

			return
		}
	}()
}

func (r *rabbitMQConsumer) handleReceived(
	ctx context.Context,
	delivery *amqp091.Delivery,
) {
	// for ensuring our handlers execute completely after shutdown
	r.deliveryRoutines <- struct{}{}

	defer func() { <-r.deliveryRoutines }()

	var meta metadata.Metadata
	if delivery.Headers != nil {
		meta = metadata.MapToMetadata(delivery.Headers)
	}

	consumerTraceOption := &consumertracing.TracingOptions{
		MessagingSystem: "rabbitmq",
		DestinationKind: "queue",
		Destination:     r.rabbitmqConsumerOptions.QueueOptions.Name,
		OtherAttributes: []attribute.KeyValue{
			semconv.MessagingRabbitmqDestinationRoutingKey(delivery.RoutingKey),
		},
	}

	ctx, beforeConsumeSpan, err := consumertracing.StartConsumerSpan(
		ctx,
		&meta,
		string(delivery.Body),
		consumerTraceOption,
	)
	if err != nil {
		r.logger.Errorf("error starting consumer span, rejecting message: %v", err)

		if !r.rabbitmqConsumerOptions.AutoAck {
			if nackErr := delivery.Nack(false, false); nackErr != nil {
				r.logger.Errorf("error sending Nack to RabbitMQ consumer: %v", nackErr)
			}
		}

		return
	}

	consumeContext := r.createConsumeContext(delivery)

	var ack, nack func()

	// if auto-ack is enabled we should not call Ack method manually it could create some unexpected errors
	if !r.rabbitmqConsumerOptions.AutoAck {
		ack = r.ackFunc(delivery, beforeConsumeSpan, consumeContext)
		nack = r.nackFunc(delivery, beforeConsumeSpan)
	}

	r.handle(ctx, ack, nack, consumeContext)
}

func (r *rabbitMQConsumer) ackFunc(
	delivery *amqp091.Delivery,
	span trace.Span,
	consumeContext messagingTypes.MessageConsumeContext,
) func() {
	return func() {
		if err := delivery.Ack(false); err != nil {
			r.logger.Error(
				"error sending ACK to RabbitMQ consumer: %v",
				consumertracing.FinishConsumerSpan(span, err),
			)

			return
		}

		r.finishSpan(span)

		for _, notification := range r.isConsumedNotifications {
			if notification != nil {
				notification(consumeContext.Message())
			}
		}
	}
}

func (r *rabbitMQConsumer) nackFunc(delivery *amqp091.Delivery, span trace.Span) func() {
	return func() {
		if err := delivery.Nack(false, true); err != nil {
			r.logger.Error(
				"error in sending Nack to RabbitMQ consumer: %v",
				consumertracing.FinishConsumerSpan(span, err),
			)

			return
		}

		r.finishSpan(span)
	}
}

func (r *rabbitMQConsumer) finishSpan(span trace.Span) {
	if err := consumertracing.FinishConsumerSpan(span, nil); err != nil {
		r.logger.Error("error finishing consumer span: %v", err)
	}
}

func (r *rabbitMQConsumer) handle(
	ctx context.Context,
	ack func(),
	nack func(),
	messageConsumeContext messagingTypes.MessageConsumeContext,
) {
	var err error
	for _, handler := range r.handlers {
		err = r.runHandlersWithRetry(ctx, handler, messageConsumeContext)
		if err != nil {
			break
		}
	}

	if err != nil {
		r.logger.Error(
			"[rabbitMQConsumer.Handle] error in handling consume message of RabbitmqMQ, prepare for nacking message",
		)

		if nack != nil && !r.rabbitmqConsumerOptions.AutoAck {
			nack()
		}
	} else if err == nil && ack != nil && !r.rabbitmqConsumerOptions.AutoAck {
		ack()
	}
}

func (r *rabbitMQConsumer) runHandlersWithRetry(
	ctx context.Context,
	handler consumer.Handler,
	messageConsumeContext messagingTypes.MessageConsumeContext,
) error {
	return retry.Do(func() error {
		if len(r.pipelines) == 0 {
			return handler.Handle(ctx, messageConsumeContext)
		}

		var lastHandler pipeline.ConsumerHandlerFunc = func(ctx context.Context) error {
			return handler.Handle(ctx, messageConsumeContext)
		}

		reversPipes := r.reversOrder(r.pipelines)
		aggregateResult := linq.From(reversPipes).
			AggregateWithSeedT(lastHandler, func(next pipeline.ConsumerHandlerFunc, pipe pipeline.ConsumerPipeline) pipeline.ConsumerHandlerFunc {
				var handlerFunc pipeline.ConsumerHandlerFunc = func(ctx context.Context) error {
					return pipe.Handle(ctx, messageConsumeContext, next)
				}

				return handlerFunc
			})

		v, ok := aggregateResult.(pipeline.ConsumerHandlerFunc)
		if !ok {
			return errors.New("consumer pipelines aggregation returned an unexpected type")
		}

		if err := v(ctx); err != nil {
			return errors.Wrap(
				err,
				"error handling consumer handlers pipeline",
			)
		}

		return nil
	}, defaultRetryOptions(ctx)...)
}

func (r *rabbitMQConsumer) createConsumeContext(
	delivery *amqp091.Delivery,
) messagingTypes.MessageConsumeContext {
	message := r.deserializeData(
		delivery.ContentType,
		delivery.Type,
		delivery.Body,
	)

	var meta metadata.Metadata
	if delivery.Headers != nil {
		meta = metadata.MapToMetadata(delivery.Headers)
	}

	consumeContext := messagingTypes.NewMessageConsumeContext(
		message,
		meta,
		delivery.ContentType,
		delivery.Type,
		delivery.Timestamp,
		delivery.DeliveryTag,
		delivery.MessageId,
		delivery.CorrelationId,
	)

	return consumeContext
}

func (r *rabbitMQConsumer) deserializeData(
	contentType string,
	eventType string,
	body []byte,
) messagingTypes.IMessage {
	if contentType == "" {
		contentType = contentTypeJSON
	}

	if len(body) == 0 {
		r.logger.Error("message body is nil or empty in the consumer")

		return nil
	}

	if contentType != contentTypeJSON {
		return nil
	}

	return r.deserializeJSON(body, eventType, contentType)
}

func (r *rabbitMQConsumer) deserializeJSON(
	body []byte,
	eventType string,
	contentType string,
) messagingTypes.IMessage {
	// consumers are registered per concrete message type (ConsumerMessageType), so we prefer
	// deserializing to that known type. The `Type` header is only a short type name provided by
	// the producer and it could be ambiguous when different packages have types with the same
	// short name (like `ProductCreatedV1` in write and read services).
	if r.rabbitmqConsumerOptions.ConsumerMessageType != nil {
		deserialize, err := r.messageSerializer.DeserializeType(
			body,
			r.rabbitmqConsumerOptions.ConsumerMessageType,
			contentType,
		)
		if err != nil {
			r.logger.Errorf(
				fmt.Sprintf(
					"error in deserilizng of type '%s' in the consumer",
					r.rabbitmqConsumerOptions.ConsumerMessageType.String(),
				),
			)

			return nil
		}

		return deserialize
	}

	deserialize, err := r.messageSerializer.Deserialize(
		body,
		eventType,
		contentType,
	) // or this to explicit type deserialization
	if err != nil {
		r.logger.Errorf(
			fmt.Sprintf(
				"error in deserilizng of type '%s' in the consumer",
				eventType,
			),
		)

		return nil
	}

	return deserialize
}

func (r *rabbitMQConsumer) reversOrder(
	values []pipeline.ConsumerPipeline,
) []pipeline.ConsumerPipeline {
	var reverseValues []pipeline.ConsumerPipeline

	for i := len(values) - 1; i >= 0; i-- {
		reverseValues = append(reverseValues, values[i])
	}

	return reverseValues
}
