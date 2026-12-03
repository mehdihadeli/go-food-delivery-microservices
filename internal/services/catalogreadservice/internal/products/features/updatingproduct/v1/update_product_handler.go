package updatingproductv1

import (
	"context"
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"
	"github.com/mehdihadeli/go-mediatr"
)

type UpdateProductHandler struct {
	log             logger.Logger
	mongoRepository productcontracts.ProductRepository
	redisRepository productcontracts.ProductCacheRepository
	tracer          tracing.AppTracer
}

func NewUpdateProductHandler(
	log logger.Logger,
	mongoRepository productcontracts.ProductRepository,
	redisRepository productcontracts.ProductCacheRepository,
	tracer tracing.AppTracer,
) *UpdateProductHandler {
	return &UpdateProductHandler{
		log:             log,
		mongoRepository: mongoRepository,
		redisRepository: redisRepository,
		tracer:          tracer,
	}
}

func (c *UpdateProductHandler) Handle(
	ctx context.Context,
	command *UpdateProduct,
) (*mediatr.Unit, error) {
	product, err := c.mongoRepository.GetProductByProductID(
		ctx,
		command.ProductID.String(),
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			fmt.Sprintf(
				"error in fetching product with productId %s in the mongo repository",
				command.ProductID,
			),
		)
	}

	if product == nil {
		return nil, customErrors.NewNotFoundErrorWrap(
			err,
			fmt.Sprintf(
				"product with productId %s not found",
				command.ProductID,
			),
		)
	}

	product.Price = command.Price
	product.Name = command.Name
	product.Description = command.Description
	product.UpdatedAt = command.UpdatedAt

	_, err = c.mongoRepository.UpdateProduct(ctx, product)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in updating product in the mongo repository",
		)
	}

	err = c.redisRepository.PutProduct(ctx, product.ID, product)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in updating product in the redis repository",
		)
	}

	c.log.Infow(
		fmt.Sprintf(
			"product with id: {%s} updated",
			product.ID,
		),
		logger.Fields{"ProductId": command.ProductID, logFieldID: product.ID},
	)

	return &mediatr.Unit{}, nil
}
