package ordergrpc

import (
	"context"
	"fmt"

	"emperror.dev/errors"
	"github.com/go-playground/validator"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	attribute2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/attribute"
	utils2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	creatingorderv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creatingorder/v1"
	gettingorderbyidv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/gettingorderbyid/v1"
	gettingordersv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/gettingorders/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/ordersdtosv1"
	sharedcontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/contracts"
	grpcOrderService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto"
	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"
	"go.opentelemetry.io/otel/attribute"
	api "go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

const logKeyID = "Id"

type OrderGrpcServiceServer struct {
	ordersMetrics *sharedcontracts.OrdersMetrics
	logger        logger.Logger
	validator     *validator.Validate
	mapper        *mapper.Mapper
}

var grpcMetricsAttr = api.WithAttributes(
	attribute.Key("MetricsType").String("Grpc"),
)

func NewOrderGrpcService(
	logger logger.Logger,
	validator *validator.Validate,
	ordersMetrics *sharedcontracts.OrdersMetrics,
	m *mapper.Mapper,
) *OrderGrpcServiceServer {
	return &OrderGrpcServiceServer{
		ordersMetrics: ordersMetrics,
		logger:        logger,
		validator:     validator,
		mapper:        m,
	}
}

func (o OrderGrpcServiceServer) CreateOrder(
	ctx context.Context,
	req *grpcOrderService.CreateOrderReq,
) (*grpcOrderService.CreateOrderRes, error) {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))
	o.ordersMetrics.CreateOrderGrpcRequests.Add(ctx, 1, grpcMetricsAttr)

	shopItemsDtos, err := mapper.Map[[]*ordersdtosv1.ShopItemDto](o.mapper, req.GetShopItems())
	if err != nil {
		return nil, err
	}

	command, err := creatingorderv1.NewCreateOrder(
		shopItemsDtos,
		req.AccountEmail,
		req.DeliveryAddress,
		req.DeliveryTime.AsTime(),
	)
	if err != nil {
		validationErr := customErrors.NewValidationErrorWrap(
			err,
			"[OrderGrpcServiceServer_CreateOrder.StructCtx] command validation failed",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_CreateOrder.StructCtx] err: %v", validationErr),
		)

		return nil, validationErr
	}

	result, err := mediatr.Send[*creatingorderv1.CreateOrder, *creatingorderv1.CreateOrderResponseDto](
		ctx,
		command,
	)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[ProductGrpcServiceServer_CreateOrder.Send] error in sending CreateOrder",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[ProductGrpcServiceServer_CreateOrder.Send] id: {%s}, err: %v",
				command.OrderID,
				err,
			),
			logger.Fields{logKeyID: command.OrderID},
		)

		return nil, err
	}

	return &grpcOrderService.CreateOrderRes{OrderId: result.OrderID.String()}, nil
}

func (o OrderGrpcServiceServer) GetOrderByID(
	ctx context.Context,
	req *grpcOrderService.GetOrderByIDReq,
) (*grpcOrderService.GetOrderByIDRes, error) {
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))
	o.ordersMetrics.GetOrderByIDGrpcRequests.Add(ctx, 1, grpcMetricsAttr)

	orderIDUUID, err := uuid.FromString(req.Id)
	if err != nil {
		badRequestErr := customErrors.NewBadRequestErrorWrap(
			err,
			"[OrderGrpcServiceServer_GetOrderByID.uuid.FromString] error in converting uuid",
		)
		o.logger.Errorf(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_GetOrderByID.uuid.FromString] err: %v",
				badRequestErr,
			),
		)

		return nil, badRequestErr
	}

	query, err := gettingorderbyidv1.NewGetOrderByID(orderIDUUID)
	if err != nil {
		validationErr := customErrors.NewValidationErrorWrap(
			err,
			"[OrderGrpcServiceServer_GetOrderByID.StructCtx] query validation failed",
		)
		o.logger.Errorf(
			fmt.Sprintf("[OrderGrpcServiceServer_GetOrderByID.StructCtx] err: %v", validationErr),
		)

		return nil, validationErr
	}

	queryResult, err := mediatr.Send[*gettingorderbyidv1.GetOrderByID, *gettingorderbyidv1.GetOrderByIDResponseDto](
		ctx,
		query,
	)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_GetOrderByID.Send] error in sending GetOrderById",
		)
		o.logger.Errorw(
			fmt.Sprintf(
				"[OrderGrpcServiceServer_GetOrderByID.Send] id: {%s}, err: %v",
				query.ID,
				err,
			),
			logger.Fields{logKeyID: query.ID},
		)

		return nil, err
	}

	q := queryResult.Order

	order, err := mapper.Map[*grpcOrderService.OrderReadModel](o.mapper, q)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_GetOrderByID.Map] error in mapping order",
		)

		return nil, utils2.TraceStatusFromContext(ctx, err)
	}

	return &grpcOrderService.GetOrderByIDRes{Order: order}, nil
}

func (o OrderGrpcServiceServer) SubmitOrder(
	ctx context.Context,
	req *grpcOrderService.SubmitOrderReq,
) (*grpcOrderService.SubmitOrderRes, error) {
	return nil, nil
}

func (o OrderGrpcServiceServer) UpdateShoppingCart(
	ctx context.Context,
	req *grpcOrderService.UpdateShoppingCartReq,
) (*grpcOrderService.UpdateShoppingCartRes, error) {
	return nil, nil
}

func (o OrderGrpcServiceServer) GetOrders(
	ctx context.Context,
	req *grpcOrderService.GetOrdersReq,
) (*grpcOrderService.GetOrdersRes, error) {
	o.ordersMetrics.GetOrdersGrpcRequests.Add(ctx, 1, grpcMetricsAttr)
	span := trace.SpanFromContext(ctx)
	span.SetAttributes(attribute2.Object("Request", req))

	query := gettingordersv1.NewGetOrders(
		&utils.ListQuery{Page: int(req.Page), Size: int(req.Size)},
	)

	queryResult, err := mediatr.Send[*gettingordersv1.GetOrders, *gettingordersv1.GetOrdersResponseDto](
		ctx,
		query,
	)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_GetOrders.Send] error in sending GetOrders",
		)
		o.logger.Error(fmt.Sprintf("[OrderGrpcServiceServer_GetOrders.Send] err: {%v}", err))

		return nil, err
	}

	ordersResponse, err := mapper.Map[*grpcOrderService.GetOrdersRes](o.mapper, queryResult.Orders)
	if err != nil {
		err = errors.WithMessage(
			err,
			"[OrderGrpcServiceServer_GetOrders.Map] error in mapping orders",
		)

		return nil, err
	}

	return ordersResponse, nil
}
