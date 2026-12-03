package consumer

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
)

type Handler interface {
	Handle(ctx context.Context, consumeContext types.MessageConsumeContext) error
}
