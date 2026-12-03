package consumer

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
)

type Connector interface {
	// ConnectConsumerHandler Add handler to existing consumer. creates new consumer if not exist
	ConnectConsumerHandler(messageType types.IMessage, consumerHandler Handler) error
	// ConnectConsumer Add a new consumer to existing message type consumers. if there is no consumer, will create a new consumer for the message type
	ConnectConsumer(messageType types.IMessage, consumer Consumer) error
}
