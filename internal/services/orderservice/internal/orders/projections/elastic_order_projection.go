package orderprojections

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/projection"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordercontracts"
)

type elasticOrderProjection struct {
	elasticOrderReadRepository ordercontracts.OrderElasticRepository
}

func NewElasticOrderProjection(
	elasticOrderReadRepository ordercontracts.OrderElasticRepository,
) projection.IProjection {
	return &elasticOrderProjection{elasticOrderReadRepository: elasticOrderReadRepository}
}

func (e elasticOrderProjection) ProcessEvent(
	ctx context.Context,
	streamEvent *models.StreamEvent,
) error {
	// TODO: Handling and projecting event to elastic read model
	return nil
}
