package ordermediatr

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/store"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	creatingorderv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1"
	gettingorderbyidv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/gettingorderbyid/v1"
	gettingordersv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/gettingorders/v1"
	orderaggregate "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	repositories2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordercontracts"
	"github.com/mehdihadeli/go-mediatr"
)

func ConfigOrdersMediator(
	logger logger.Logger,
	mongoOrderReadRepository repositories2.OrderMongoRepository,
	orderAggregateStore store.AggregateStore[*orderaggregate.Order],
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) error {
	// https://stackoverflow.com/questions/72034479/how-to-implement-generic-interfaces
	err := mediatr.RegisterRequestHandler[*creatingorderv1.CreateOrder, *creatingorderv1.CreateOrderResponseDto](
		creatingorderv1.NewCreateOrderHandler(logger, orderAggregateStore, tracer, m),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*gettingorderbyidv1.GetOrderByID, *gettingorderbyidv1.GetOrderByIDResponseDto](
		gettingorderbyidv1.NewGetOrderByIDHandler(logger, mongoOrderReadRepository, tracer, m),
	)
	if err != nil {
		return err
	}

	err = mediatr.RegisterRequestHandler[*gettingordersv1.GetOrders, *gettingordersv1.GetOrdersResponseDto](
		gettingordersv1.NewGetOrdersHandler(logger, mongoOrderReadRepository, tracer, m),
	)
	if err != nil {
		return err
	}

	return nil
}
