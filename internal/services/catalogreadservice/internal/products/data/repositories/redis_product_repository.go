package productrepositories

import (
	"context"
	"encoding/json"
	"fmt"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/attribute"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productmodels"
	"github.com/redis/go-redis/v9"
	attribute2 "go.opentelemetry.io/otel/attribute"
)

const (
	redisProductPrefixKey = "product_read_service"
)

type redisProductRepository struct {
	log         logger.Logger
	redisClient redis.UniversalClient
	tracer      tracing.AppTracer
}

func NewRedisProductRepository(
	log logger.Logger,
	redisClient redis.UniversalClient,
	tracer tracing.AppTracer,
) productcontracts.ProductCacheRepository {
	return &redisProductRepository{
		log:         log,
		redisClient: redisClient,
		tracer:      tracer,
	}
}

func (r *redisProductRepository) PutProduct(
	ctx context.Context,
	key string,
	product *productmodels.Product,
) error {
	ctx, span := r.tracer.Start(ctx, "redisRepository.PutProduct")
	span.SetAttributes(
		attribute2.String(logFieldPrefixKey, r.getRedisProductPrefixKey()),
	)

	span.SetAttributes(attribute2.String(logFieldKey, key))
	defer span.End()

	productBytes, err := json.Marshal(product)
	if err != nil {
		return utils.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"error marshaling product",
			),
		)
	}

	if err := r.redisClient.HSetNX(ctx, r.getRedisProductPrefixKey(), key, productBytes).Err(); err != nil {
		return utils.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"error in updating product with key %s",
					key,
				),
			),
		)
	}

	span.SetAttributes(attribute.Object(logFieldProduct, product))

	r.log.Infow(
		fmt.Sprintf(
			"product with key '%s', prefix '%s'  updated successfully",
			key,
			r.getRedisProductPrefixKey(),
		),
		logger.Fields{
			logFieldProduct:   product,
			logFieldID:        product.ProductID,
			logFieldKey:       key,
			logFieldPrefixKey: r.getRedisProductPrefixKey(),
		},
	)

	return nil
}

func (r *redisProductRepository) GetProductByID(
	ctx context.Context,
	key string,
) (*productmodels.Product, error) {
	ctx, span := r.tracer.Start(ctx, "redisRepository.GetProductById")
	span.SetAttributes(
		attribute2.String(logFieldPrefixKey, r.getRedisProductPrefixKey()),
	)

	span.SetAttributes(attribute2.String(logFieldKey, key))
	defer span.End()

	productBytes, err := r.redisClient.HGet(ctx, r.getRedisProductPrefixKey(), key).
		Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}

		return nil, utils.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"error in getting product with Key %s from database",
					key,
				),
			),
		)
	}

	var product productmodels.Product
	if err := json.Unmarshal(productBytes, &product); err != nil {
		return nil, utils.TraceErrStatusFromSpan(span, err)
	}

	span.SetAttributes(attribute.Object(logFieldProduct, product))

	r.log.Infow(
		fmt.Sprintf(
			"product with with key '%s', prefix '%s' laoded",
			key,
			r.getRedisProductPrefixKey(),
		),
		logger.Fields{
			logFieldProduct:   product,
			logFieldID:        product.ProductID,
			logFieldKey:       key,
			logFieldPrefixKey: r.getRedisProductPrefixKey(),
		},
	)

	return &product, nil
}

func (r *redisProductRepository) DeleteProduct(
	ctx context.Context,
	key string,
) error {
	ctx, span := r.tracer.Start(ctx, "redisRepository.DeleteProduct")
	span.SetAttributes(
		attribute2.String(logFieldPrefixKey, r.getRedisProductPrefixKey()),
	)

	span.SetAttributes(attribute2.String(logFieldKey, key))
	defer span.End()

	if err := r.redisClient.HDel(ctx, r.getRedisProductPrefixKey(), key).Err(); err != nil {
		return utils.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"error in deleting product with key %s",
					key,
				),
			),
		)
	}

	r.log.Infow(
		fmt.Sprintf(
			"product with key %s, prefix: %s deleted successfully",
			key,
			r.getRedisProductPrefixKey(),
		),
		logger.Fields{logFieldKey: key, logFieldPrefixKey: r.getRedisProductPrefixKey()},
	)

	return nil
}

func (r *redisProductRepository) DeleteAllProducts(ctx context.Context) error {
	ctx, span := r.tracer.Start(ctx, "redisRepository.DeleteAllProducts")

	span.SetAttributes(
		attribute2.String(logFieldPrefixKey, r.getRedisProductPrefixKey()),
	)
	defer span.End()

	if err := r.redisClient.Del(ctx, r.getRedisProductPrefixKey()).Err(); err != nil {
		return utils.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"error in deleting all products",
			),
		)
	}

	r.log.Infow(
		"all products deleted",
		logger.Fields{logFieldPrefixKey: r.getRedisProductPrefixKey()},
	)

	return nil
}

func (r *redisProductRepository) getRedisProductPrefixKey() string {
	return redisProductPrefixKey
}
