package gettingproductbyidv1

import (
	"context"
	"fmt"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productdtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productmodels"
)

type GetProductByIdHandler struct {
	log             logger.Logger
	mongoRepository productcontracts.ProductRepository
	redisRepository productcontracts.ProductCacheRepository
	tracer          tracing.AppTracer
}

func NewGetProductByIdHandler(
	log logger.Logger,
	mongoRepository productcontracts.ProductRepository,
	redisRepository productcontracts.ProductCacheRepository,
	tracer tracing.AppTracer,
) *GetProductByIdHandler {
	return &GetProductByIdHandler{
		log:             log,
		mongoRepository: mongoRepository,
		redisRepository: redisRepository,
		tracer:          tracer,
	}
}

func (q *GetProductByIdHandler) Handle(
	ctx context.Context,
	query *GetProductById,
) (*GetProductByIdResponseDto, error) {
	redisProduct, err := q.redisRepository.GetProductById(
		ctx,
		query.Id.String(),
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			fmt.Sprintf(
				"error in getting product with id %d in the redis repository",
				query.Id,
			),
		)
	}

	var product *productmodels.Product

	if redisProduct != nil {
		product = redisProduct
	} else {
		var mongoProduct *productmodels.Product
		mongoProduct, err = q.mongoRepository.GetProductById(ctx, query.Id.String())
		if err != nil {
			return nil, customErrors.NewApplicationErrorWrap(err, fmt.Sprintf("error in getting product with id %d in the mongo repository", query.Id))
		}
		if mongoProduct == nil {
			mongoProduct, err = q.mongoRepository.GetProductByProductId(ctx, query.Id.String())
		}
		if err != nil {
			return nil, err
		}

		product = mongoProduct
		err = q.redisRepository.PutProduct(ctx, product.Id, product)
		if err != nil {
			return new(GetProductByIdResponseDto), err
		}
	}

	productDto, err := mapper.Map[*productdtos.ProductDto](product)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in the mapping product",
		)
	}

	q.log.Infow(
		fmt.Sprintf(
			"product with id: {%s} fetched",
			query.Id,
		),
		logger.Fields{"ProductId": product.ProductId, "Id": product.Id},
	)

	return &GetProductByIdResponseDto{Product: productDto}, nil
}
