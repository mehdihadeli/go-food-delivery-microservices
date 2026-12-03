package gettingordersv1

import (
	"context"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordercontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
)

type GetOrdersHandler struct {
	log                      logger.Logger
	mongoOrderReadRepository ordercontracts.OrderMongoRepository
	tracer                   tracing.AppTracer
	mapper                   *mapper.Mapper
}

func NewGetOrdersHandler(
	log logger.Logger,
	mongoOrderReadRepository ordercontracts.OrderMongoRepository,
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) *GetOrdersHandler {
	return &GetOrdersHandler{
		log:                      log,
		mongoOrderReadRepository: mongoOrderReadRepository,
		tracer:                   tracer,
		mapper:                   m,
	}
}

func (c *GetOrdersHandler) Handle(
	ctx context.Context,
	query *GetOrders,
) (*GetOrdersResponseDto, error) {
	products, err := c.mongoOrderReadRepository.GetAllOrders(ctx, query.ListQuery)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[GetOrdersHandler_Handle.GetAllOrders] error in getting orders in the repository",
		)
	}

	listResultDto, err := utils.ListResultToListResultDto[*ordersdtosv1.OrderReadDto](c.mapper, products)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[GetOrdersHandler_Handle.ListResultToListResultDto] error in the mapping ListResultToListResultDto",
		)
	}

	c.log.Info("[GetOrdersHandler.Handle] orders fetched")

	return &GetOrdersResponseDto{Orders: listResultDto}, nil
}
