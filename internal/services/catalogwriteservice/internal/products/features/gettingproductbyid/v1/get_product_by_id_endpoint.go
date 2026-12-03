package gettingproductbyidv1

import (
	"net/http"

	"emperror.dev/errors"
	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/web/route"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	productfxparams "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/fxparams"
	"github.com/mehdihadeli/go-mediatr"
)

type getProductByIDEndpoint struct {
	productfxparams.ProductRouteParams
}

func NewGetProductByIDEndpoint(
	params productfxparams.ProductRouteParams,
) route.Endpoint {
	return &getProductByIDEndpoint{ProductRouteParams: params}
}

func (ep *getProductByIDEndpoint) MapEndpoint() {
	ep.ProductsGroup.GET("/:id", ep.handler())
}

// GetProductByID
// @Tags Products
// @Summary Get product by id
// @Description Get product by id
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} GetProductByIDResponseDto
// @Router /api/v1/products/{id} [get].
func (ep *getProductByIDEndpoint) handler() echo.HandlerFunc {
	return func(c echo.Context) error {
		ctx := c.Request().Context()

		request := &GetProductByIDRequestDto{}
		if err := c.Bind(request); err != nil {
			badRequestErr := customErrors.NewBadRequestErrorWrap(
				err,
				"error in the binding request",
			)

			return badRequestErr
		}

		query, err := NewGetProductByIDWithValidation(request.ProductID)
		if err != nil {
			return err
		}

		queryResult, err := mediatr.Send[*GetProductByID, *GetProductByIDResponseDto](
			ctx,
			query,
		)
		if err != nil {
			return errors.WithMessage(
				err,
				"error in sending GetProductByID",
			)
		}

		return c.JSON(http.StatusOK, queryResult)
	}
}
