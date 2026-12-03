package deletingproductv1

import (
	"context"
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"
	"github.com/mehdihadeli/go-mediatr"
)

type DeleteProductCommand struct {
	log             logger.Logger
	mongoRepository productcontracts.ProductRepository
	redisRepository productcontracts.ProductCacheRepository
	tracer          tracing.AppTracer
}

func NewDeleteProductHandler(
	log logger.Logger,
	repository productcontracts.ProductRepository,
	redisRepository productcontracts.ProductCacheRepository,
	tracer tracing.AppTracer,
) *DeleteProductCommand {
	return &DeleteProductCommand{
		log:             log,
		mongoRepository: repository,
		redisRepository: redisRepository,
		tracer:          tracer,
	}
}

func (c *DeleteProductCommand) Handle(
	ctx context.Context,
	command *DeleteProduct,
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

	if err := c.mongoRepository.DeleteProductByID(ctx, product.ID); err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in deleting product in the mongo repository",
		)
	}

	err = c.redisRepository.DeleteProduct(ctx, product.ID)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in deleting product in the redis repository",
		)
	}

	c.log.Infow(
		fmt.Sprintf(
			"product with id: {%s} deleted",
			product.ID,
		),
		logger.Fields{"ProductId": command.ProductID, "Id": product.ID},
	)

	return &mediatr.Unit{}, nil
}
