package creatingorderv1

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/store"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	orderaggregate "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	ordervalueobjects "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/valueobjects"
)

type CreateOrderHandler struct {
	log logger.Logger
	// goland can't detect this generic type, but it is ok in vscode
	aggregateStore store.AggregateStore[*orderaggregate.Order]
	tracer         tracing.AppTracer
	mapper         *mapper.Mapper
}

func NewCreateOrderHandler(
	log logger.Logger,
	aggregateStore store.AggregateStore[*orderaggregate.Order],
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) *CreateOrderHandler {
	return &CreateOrderHandler{log: log, aggregateStore: aggregateStore, tracer: tracer, mapper: m}
}

func (c *CreateOrderHandler) Handle(
	ctx context.Context,
	command *CreateOrder,
) (*CreateOrderResponseDto, error) {
	shopItems, err := mapper.Map[[]*ordervalueobjects.ShopItem](c.mapper, command.ShopItems)
	if err != nil {
		return nil,
			customErrors.NewApplicationErrorWrap(
				err,
				"[CreateOrderHandler_Handle.Map] error in the mapping shopItems",
			)
	}

	order, err := orderaggregate.NewOrder(
		command.OrderID,
		shopItems,
		command.AccountEmail,
		command.DeliveryAddress,
		command.DeliveryTime,
		command.CreatedAt,
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[CreateOrderHandler_Handle.NewOrder] error in creating new order",
		)
	}

	_, err = c.aggregateStore.Store(ctx, order, nil)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"[CreateOrderHandler_Handle.Store] error in storing order aggregate",
		)
	}

	response := &CreateOrderResponseDto{OrderID: order.ID()}

	c.log.Infow(
		fmt.Sprintf("[CreateOrderHandler.Handle] order with id: {%s} created", command.OrderID),
		logger.Fields{"ProductId": command.OrderID},
	)

	return response, nil
}
