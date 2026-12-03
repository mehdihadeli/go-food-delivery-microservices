package ordercontracts

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	orderreadmodels "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/readmodels"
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
	GetOrderByID(ctx context.Context, id uuid.UUID) (*orderreadmodels.OrderReadModel, error)
	GetOrderByOrderID(ctx context.Context, orderID uuid.UUID) (*orderreadmodels.OrderReadModel, error)
	CreateOrder(
		ctx context.Context,
		order *orderreadmodels.OrderReadModel,
	) (*orderreadmodels.OrderReadModel, error)
	UpdateOrder(
		ctx context.Context,
		order *orderreadmodels.OrderReadModel,
	) (*orderreadmodels.OrderReadModel, error)
	DeleteOrderByID(ctx context.Context, id uuid.UUID) error
}

type OrderElasticRepository interface {
	orderReadRepository
}

type OrderMongoRepository interface {
	orderReadRepository
}
