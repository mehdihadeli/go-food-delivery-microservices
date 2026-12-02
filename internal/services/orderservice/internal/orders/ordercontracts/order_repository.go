package ordercontracts

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/readmodels"

	uuid "github.com/satori/go.uuid"
)

type orderReadRepository interface {
	GetAllOrders(
		ctx context.Context,
		listQuery *utils.ListQuery,
	) (*utils.ListResult[*orderreadmodels.OrderReadModel], error)
	SearchOrders(
		ctx context.Context,
		searchText string,
		listQuery *utils.ListQuery,
	) (*utils.ListResult[*orderreadmodels.OrderReadModel], error)
	GetOrderById(ctx context.Context, uuid uuid.UUID) (*orderreadmodels.OrderReadModel, error)
	GetOrderByOrderId(ctx context.Context, orderId uuid.UUID) (*orderreadmodels.OrderReadModel, error)
	CreateOrder(
		ctx context.Context,
		order *orderreadmodels.OrderReadModel,
	) (*orderreadmodels.OrderReadModel, error)
	UpdateOrder(
		ctx context.Context,
		order *orderreadmodels.OrderReadModel,
	) (*orderreadmodels.OrderReadModel, error)
	DeleteOrderByID(ctx context.Context, uuid uuid.UUID) error
}

type OrderElasticRepository interface {
	orderReadRepository
}

type OrderMongoRepository interface {
	orderReadRepository
}
