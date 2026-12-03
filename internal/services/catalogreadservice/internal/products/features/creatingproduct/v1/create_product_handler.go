package creatingproductv1

import (
	"context"
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productmodels"
)

type CreateProductHandler struct {
	log             logger.Logger
	mongoRepository productcontracts.ProductRepository
	redisRepository productcontracts.ProductCacheRepository
	tracer          tracing.AppTracer
}

func NewCreateProductHandler(
	log logger.Logger,
	mongoRepository productcontracts.ProductRepository,
	redisRepository productcontracts.ProductCacheRepository,
	tracer tracing.AppTracer,
) *CreateProductHandler {
	return &CreateProductHandler{
		log:             log,
		mongoRepository: mongoRepository,
		redisRepository: redisRepository,
		tracer:          tracer,
	}
}

func (c *CreateProductHandler) Handle(
	ctx context.Context,
	command *CreateProduct,
) (*CreateProductResponseDto, error) {
	product := &productmodels.Product{
		ID:          command.ID, // we generate id ourselves because auto generate mongo string id column with type _id is not an uuid
		ProductID:   command.ProductID,
		Name:        command.Name,
		Description: command.Description,
		Price:       command.Price,
		CreatedAt:   command.CreatedAt,
	}

	createdProduct, err := c.mongoRepository.CreateProduct(ctx, product)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in creating product in the mongo repository",
		)
	}

	err = c.redisRepository.PutProduct(ctx, createdProduct.ID, createdProduct)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in creating product in the redis repository",
		)
	}

	response := &CreateProductResponseDto{ID: createdProduct.ID}

	c.log.Infow(
		fmt.Sprintf(
			"product with id: {%s} created",
			product.ID,
		),
		logger.Fields{"ProductId": command.ProductID, "Id": product.ID},
	)

	return response, nil
}
