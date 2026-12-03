package gettingproductsv1

import (
	"context"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productdtos"
)

type GetProductsHandler struct {
	log             logger.Logger
	mongoRepository productcontracts.ProductRepository
	tracer          tracing.AppTracer
	mapper          *mapper.Mapper
}

func NewGetProductsHandler(
	log logger.Logger,
	mongoRepository productcontracts.ProductRepository,
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) *GetProductsHandler {
	return &GetProductsHandler{
		log:             log,
		mongoRepository: mongoRepository,
		tracer:          tracer,
		mapper:          m,
	}
}

func (c *GetProductsHandler) Handle(
	ctx context.Context,
	query *GetProducts,
) (*GetProductsResponseDto, error) {
	products, err := c.mongoRepository.GetAllProducts(ctx, query.ListQuery)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in getting products in the repository",
		)
	}

	listResultDto, err := utils.ListResultToListResultDto[*productdtos.ProductDto](
		c.mapper,
		products,
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in the mapping ListResultToListResultDto",
		)
	}

	c.log.Info("products fetched")

	return &GetProductsResponseDto{Products: listResultDto}, nil
}
