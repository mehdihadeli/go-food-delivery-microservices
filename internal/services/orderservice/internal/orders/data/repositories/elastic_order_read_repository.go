package orderrepositories

import (
	"context"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	orderreadmodels "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/readmodels"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordercontracts"
	uuid "github.com/satori/go.uuid"
)

type elasticOrderReadRepository struct {
	log           logger.Logger
	elasticClient *elasticsearch.Client
	tracer        tracing.AppTracer
}

func NewElasticOrderReadRepository(
	log logger.Logger,
	elasticClient *elasticsearch.Client,
	tracer tracing.AppTracer,
) ordercontracts.OrderElasticRepository {
	return &elasticOrderReadRepository{log: log, elasticClient: elasticClient, tracer: tracer}
}

func (e elasticOrderReadRepository) GetAllOrders(
	ctx context.Context,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*orderreadmodels.OrderReadModel], error) {
	// TODO implement me
	panic("implement me")
}

func (e elasticOrderReadRepository) SearchOrders(
	ctx context.Context,
	searchText string,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*orderreadmodels.OrderReadModel], error) {
	// TODO implement me
	panic("implement me")
}

func (e elasticOrderReadRepository) GetOrderByID(
	ctx context.Context,
	_ uuid.UUID,
) (*orderreadmodels.OrderReadModel, error) {
	// TODO implement me
	panic("implement me")
}

func (e elasticOrderReadRepository) GetOrderByOrderID(
	ctx context.Context,
	_ uuid.UUID,
) (*orderreadmodels.OrderReadModel, error) {
	// TODO implement me
	panic("implement me")
}

func (e elasticOrderReadRepository) CreateOrder(
	ctx context.Context,
	order *orderreadmodels.OrderReadModel,
) (*orderreadmodels.OrderReadModel, error) {
	// TODO implement me
	panic("implement me")
}

func (e elasticOrderReadRepository) UpdateOrder(
	ctx context.Context,
	order *orderreadmodels.OrderReadModel,
) (*orderreadmodels.OrderReadModel, error) {
	// TODO implement me
	panic("implement me")
}

func (e elasticOrderReadRepository) DeleteOrderByID(_ context.Context, _ uuid.UUID) error {
	// TODO implement me
	panic("implement me")
}
