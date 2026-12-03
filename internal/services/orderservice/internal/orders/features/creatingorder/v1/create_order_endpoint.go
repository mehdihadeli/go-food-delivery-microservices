package creatingorderv1

import (
	"fmt"
	"net/http"
	"time"

	"emperror.dev/errors"
	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/web/route"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/orderparams"
	"github.com/mehdihadeli/go-mediatr"
)

type createOrderEndpoint struct {
	orderparams.OrderRouteParams
}

func NewCreteOrderEndpoint(params orderparams.OrderRouteParams) route.Endpoint {
	return &createOrderEndpoint{OrderRouteParams: params}
}

func (ep *createOrderEndpoint) MapEndpoint() {
	ep.OrdersGroup.POST("", ep.handler())
}

// Create Order
// @Tags Orders
// @Summary Create order
// @Description Create new order
// @Accept json
// @Produce json
// @Param CreateOrderRequestDto body CreateOrderRequestDto true "Order data"
// @Success 201 {object} CreateOrderResponseDto
// @Router /api/v1/orders [post].
func (ep *createOrderEndpoint) handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()
		ep.OrdersMetrics.CreateOrderHTTPRequests.Add(ctx, 1)

		request := &CreateOrderRequestDto{}
		if err := c.Bind(request); err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[createOrderEndpoint_handler.Bind] error in the binding request",
			)
			ep.Logger.Errorf(
				fmt.Sprintf("[createOrderEndpoint_handler.Bind] err: %v", badRequestErr),
			)

			return badRequestErr
		}

		command, err := NewCreateOrder(
			request.ShopItems,
			request.AccountEmail,
			request.DeliveryAddress,
			time.Time(request.DeliveryTime),
		)
		if err != nil {
			validationErr := customErrors.NewValidationErrorWrap(
				err,
				"[createOrderEndpoint_handler.StructCtx] command validation failed",
			)
			ep.Logger.Errorf(
				fmt.Sprintf("[createOrderEndpoint_handler.StructCtx] err: %v", validationErr),
			)

			return validationErr
		}

		result, err := mediatr.Send[*CreateOrder, *CreateOrderResponseDto](
			ctx,
			command,
		)
		if err != nil {
			err = errors.WithMessage(
				err,
				"[createOrderEndpoint_handler.Send] error in sending CreateOrder",
			)
			ep.Logger.Errorw(
				fmt.Sprintf(
					"[createOrderEndpoint_handler.Send] id: {%s}, err: %v",
					command.OrderID,
					err,
				),
				logger.Fields{"Id": command.OrderID},
			)

			return err
		}

		return c.JSON(http.StatusCreated, result)
	}
}
