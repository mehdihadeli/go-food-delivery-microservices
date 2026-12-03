package searchingproductv1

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

type SearchProductsHandler struct {
	log             logger.Logger
	mongoRepository productcontracts.ProductRepository
	tracer          tracing.AppTracer
	mapper          *mapper.Mapper
}

func NewSearchProductsHandler(
	log logger.Logger,
	repository productcontracts.ProductRepository,
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) *SearchProductsHandler {
	return &SearchProductsHandler{
		log:             log,
		mongoRepository: repository,
		tracer:          tracer,
		mapper:          m,
	}
}

func (c *SearchProductsHandler) Handle(
	ctx context.Context,
	query *SearchProducts,
) (*SearchProductsResponseDto, error) {
	products, err := c.mongoRepository.SearchProducts(
		ctx,
		query.SearchText,
		query.ListQuery,
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in searching products in the repository",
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

	return &SearchProductsResponseDto{Products: listResultDto}, nil
}
