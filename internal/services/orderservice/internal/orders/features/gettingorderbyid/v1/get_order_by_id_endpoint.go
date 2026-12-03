package gettingorderbyidv1

import (
	"fmt"
	"net/http"

	"emperror.dev/errors"
	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/web/route"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/orderparams"
	"github.com/mehdihadeli/go-mediatr"
)

type getOrderByIDEndpoint struct {
	orderparams.OrderRouteParams
}

func NewGetOrderByIDEndpoint(params orderparams.OrderRouteParams) route.Endpoint {
	return &getOrderByIDEndpoint{OrderRouteParams: params}
}

func (ep *getOrderByIDEndpoint) MapEndpoint() {
	ep.OrdersGroup.GET("/:id", ep.handler())
}

// Get Order By ID
// @Tags Orders
// @Summary Get order by id
// @Description Get order by id
// @Accept json
// @Produce json
// @Param id path string true "Order ID"
// @Success 200 {object} GetOrderByIdResponseDto
// @Router /api/v1/orders/{id} [get].
func (ep *getOrderByIDEndpoint) handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()
		ep.OrdersMetrics.GetOrderByIDHTTPRequests.Add(ctx, 1)

		request := &GetOrderByIDRequestDto{}
		if err := c.Bind(request); err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"[getProductByIdEndpoint_handler.Bind] error in the binding request",
			)
			ep.Logger.Errorf(
				fmt.Sprintf("[getProductByIdEndpoint_handler.Bind] err: %v", badRequestErr),
			)

			return badRequestErr
		}

		query, err := NewGetOrderByID(request.ID)
		if err != nil {
			validationErr := customErrors.NewValidationErrorWrap(
				err,
				"[getProductByIdEndpoint_handler.StructCtx]  query validation failed",
			)
			ep.Logger.Errorf("[getProductByIdEndpoint_handler.StructCtx] err: %v", validationErr)

			return validationErr
		}

		queryResult, err := mediatr.Send[*GetOrderByID, *GetOrderByIDResponseDto](
			ctx,
			query,
		)
		if err != nil {
			err = errors.WithMessage(
				err,
				"[getProductByIdEndpoint_handler.Send] error in sending GetOrderById",
			)
			ep.Logger.Errorw(
				fmt.Sprintf(
					"[getProductByIdEndpoint_handler.Send] id: {%s}, err: %v",
					query.ID,
					err,
				),
				logger.Fields{logKeyID: query.ID},
			)

			return err
		}

		return c.JSON(http.StatusOK, queryResult)
	}
}
