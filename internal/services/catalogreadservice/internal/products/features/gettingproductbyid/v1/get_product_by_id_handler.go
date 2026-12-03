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

type GetProductByIDHandler struct {
	log             logger.Logger
	mongoRepository productcontracts.ProductRepository
	redisRepository productcontracts.ProductCacheRepository
	tracer          tracing.AppTracer
	mapper          *mapper.Mapper
}

func NewGetProductByIDHandler(
	log logger.Logger,
	mongoRepository productcontracts.ProductRepository,
	redisRepository productcontracts.ProductCacheRepository,
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) *GetProductByIDHandler {
	return &GetProductByIDHandler{
		log:             log,
		mongoRepository: mongoRepository,
		redisRepository: redisRepository,
		tracer:          tracer,
		mapper:          m,
	}
}

func (q *GetProductByIDHandler) Handle(
	ctx context.Context,
	query *GetProductByID,
) (*GetProductByIDResponseDto, error) {
	redisProduct, err := q.redisRepository.GetProductByID(
		ctx,
		query.ID.String(),
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			fmt.Sprintf(
				"error in getting product with id %d in the redis repository",
				query.ID,
			),
		)
	}

	product := redisProduct
	if product == nil {
		product, err = q.getProductFromMongo(ctx, query)
		if err != nil {
			return nil, err
		}

		err = q.redisRepository.PutProduct(ctx, product.ID, product)
		if err != nil {
			return new(GetProductByIDResponseDto), err
		}
	}

	productDto, err := mapper.Map[*productdtos.ProductDto](q.mapper, product)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in the mapping product",
		)
	}

	q.log.Infow(
		fmt.Sprintf(
			"product with id: {%s} fetched",
			query.ID,
		),
		logger.Fields{"ProductId": product.ProductID, "Id": product.ID},
	)

	return &GetProductByIDResponseDto{Product: productDto}, nil
}

func (q *GetProductByIDHandler) getProductFromMongo(
	ctx context.Context,
	query *GetProductByID,
) (*productmodels.Product, error) {
	mongoProduct, err := q.mongoRepository.GetProductByID(ctx, query.ID.String())
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			fmt.Sprintf("error in getting product with id %d in the mongo repository", query.ID),
		)
	}

	if mongoProduct == nil {
		mongoProduct, err = q.mongoRepository.GetProductByProductID(ctx, query.ID.String())
	}

	if err != nil {
		return nil, err
	}

	return mongoProduct, nil
}
