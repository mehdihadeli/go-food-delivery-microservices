package projection

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
)

type IProjection interface {
	ProcessEvent(ctx context.Context, streamEvent *models.StreamEvent) error
}
