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

const logKeyID = "Id"

type GetOrderByIDHandler struct {
	log                  logger.Logger
	orderMongoRepository ordercontracts.OrderMongoRepository
	tracer               tracing.AppTracer
	mapper               *mapper.Mapper
}

func NewGetOrderByIDHandler(
	log logger.Logger,
	orderMongoRepository ordercontracts.OrderMongoRepository,
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) *GetOrderByIDHandler {
	return &GetOrderByIDHandler{
		log:                  log,
		orderMongoRepository: orderMongoRepository,
		tracer:               tracer,
		mapper:               m,
	}
}

func (q *GetOrderByIDHandler) Handle(
	ctx context.Context,
	query *GetOrderByID,
) (*GetOrderByIDResponseDto, error) {
	// get order by order-read id
	order, err := q.orderMongoRepository.GetOrderByID(ctx, query.ID)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			fmt.Sprintf(
				"[GetOrderByIdHandler_Handle.GetProductById] error in getting order with id %s in the mongo repository",
				query.ID.String(),
			),
		)
	}

	if order == nil {
		// get order by order-write id
		order, err = q.orderMongoRepository.GetOrderByOrderID(ctx, query.ID)
		if err != nil {
			return nil, customErrors.NewApplicationErrorWrap(
				err,
				fmt.Sprintf(
					"[GetOrderByIdHandler_Handle.GetProductById] error in getting order with orderId %s in the mongo repository",
					query.ID.String(),
				),
			)
		}
	}

	orderDto, err := mapper.Map[*ordersdtosv1.OrderReadDto](q.mapper, order)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[GetOrderByIdHandler_Handle.Map] error in the mapping order",
		)
	}

	q.log.Infow(
		fmt.Sprintf("[GetOrderByIdHandler.Handle] order with id: {%s} fetched", query.ID.String()),
		logger.Fields{logKeyID: query.ID},
	)

	return &GetOrderByIDResponseDto{Order: orderDto}, nil
}
