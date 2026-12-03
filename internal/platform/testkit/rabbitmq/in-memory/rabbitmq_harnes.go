package in_memory

import (
	"context"

	consumer2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/consumer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
)

type RabbitmqInMemoryHarnesses struct {
	publishedMessage []types.IMessage
	consumedMessage  []types.IMessage
	consumerHandlers map[types.IMessage][]consumer2.Handler
}

func NewRabbitmqInMemoryHarnesses() *RabbitmqInMemoryHarnesses {
	return &RabbitmqInMemoryHarnesses{}
}

func (r *RabbitmqInMemoryHarnesses) PublishMessage(
	ctx context.Context,
	message types.IMessage,
	meta metadata.Metadata,
) error {
	r.publishedMessage = append(r.publishedMessage, message)

	return nil
}

func (r *RabbitmqInMemoryHarnesses) PublishMessageWithTopicName(
	ctx context.Context,
	message types.IMessage,
	meta metadata.Metadata,
	topicOrExchangeName string,
) error {
	r.publishedMessage = append(r.publishedMessage, message)

	return nil
}

func (r *RabbitmqInMemoryHarnesses) IsProduced(_ func(message types.IMessage)) {
}

func (r *RabbitmqInMemoryHarnesses) AddMessageConsumedHandler(_ func(message types.IMessage)) {
}

func (r *RabbitmqInMemoryHarnesses) Start(_ context.Context) error {
	return nil
}

func (r *RabbitmqInMemoryHarnesses) Stop(_ context.Context) error {
	return nil
}

func (r *RabbitmqInMemoryHarnesses) ConnectConsumerHandler(
	messageType types.IMessage,
	consumerHandler consumer2.Handler,
) error {
	r.consumerHandlers[messageType] = append(r.consumerHandlers[messageType], consumerHandler)

	return nil
}

func (r *RabbitmqInMemoryHarnesses) ConnectConsumer(
	_ types.IMessage,
	_ consumer2.Consumer,
) error {
	return nil
}

func (r *RabbitmqInMemoryHarnesses) PublishedMessages() []types.IMessage {
	return r.publishedMessage
}

func (r *RabbitmqInMemoryHarnesses) ConsumedMessages() []types.IMessage {
	return r.consumedMessage
}
