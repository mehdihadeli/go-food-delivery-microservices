package gettingorderbyidv1

import (
	"context"
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordercontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
)

type GetOrderByIdHandler struct {
	log                  logger.Logger
	orderMongoRepository ordercontracts.OrderMongoRepository
	tracer               tracing.AppTracer
}

func NewGetOrderByIdHandler(
	log logger.Logger,
	orderMongoRepository ordercontracts.OrderMongoRepository,
	tracer tracing.AppTracer,
) *GetOrderByIdHandler {
	return &GetOrderByIdHandler{
		log:                  log,
		orderMongoRepository: orderMongoRepository,
		tracer:               tracer,
	}
}

func (q *GetOrderByIdHandler) Handle(
	ctx context.Context,
	query *GetOrderById,
) (*GetOrderByIdResponseDto, error) {
	// get order by order-read id
	order, err := q.orderMongoRepository.GetOrderById(ctx, query.Id)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			fmt.Sprintf(
				"[GetOrderByIdHandler_Handle.GetProductById] error in getting order with id %s in the mongo repository",
				query.Id.String(),
			),
		)
	}

	if order == nil {
		// get order by order-write id
		order, err = q.orderMongoRepository.GetOrderByOrderId(ctx, query.Id)
		if err != nil {
			return nil, customErrors.NewApplicationErrorWrap(
				err,
				fmt.Sprintf(
					"[GetOrderByIdHandler_Handle.GetProductById] error in getting order with orderId %s in the mongo repository",
					query.Id.String(),
				),
			)
		}
	}

	orderDto, err := mapper.Map[*ordersdtosv1.OrderReadDto](order)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[GetOrderByIdHandler_Handle.Map] error in the mapping order",
		)
	}

	q.log.Infow(
		fmt.Sprintf("[GetOrderByIdHandler.Handle] order with id: {%s} fetched", query.Id.String()),
		logger.Fields{"Id": query.Id},
	)

	return &GetOrderByIdResponseDto{Order: orderDto}, nil
}
