package producer

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
)

type Producer interface {
	PublishMessage(ctx context.Context, message types.IMessage, meta metadata.Metadata) error
	PublishMessageWithTopicName(
		ctx context.Context,
		message types.IMessage,
		meta metadata.Metadata,
		topicOrExchangeName string,
	) error
	IsProduced(func(message types.IMessage))
}
