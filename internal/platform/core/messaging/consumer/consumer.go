package consumer

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
)

type Consumer interface {
	Start(ctx context.Context) error
	Stop() error
	ConnectHandler(handler Handler)
	IsConsumed(func(message types.IMessage))
	GetName() string
}
