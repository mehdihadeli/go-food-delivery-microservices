package productrepositories

// https://github.com/Kamva/mgm
// https://github.com/mongodb/mongo-go-driver
// https://blog.logrocket.com/how-to-use-mongodb-with-go/
// https://www.mongodb.com/docs/drivers/go/current/quick-reference/
// https://www.mongodb.com/docs/drivers/go/current/fundamentals/bson/
// https://www.mongodb.com/docs

import (
	"context"
	"fmt"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/data"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb/repository"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/attribute"
	utils2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	data2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productmodels"
	uuid2 "github.com/satori/go.uuid"
	"go.mongodb.org/mongo-driver/mongo"
	attribute2 "go.opentelemetry.io/otel/attribute"
)

const (
	productCollection = "products"
)

type mongoProductRepository struct {
	log                    logger.Logger
	mongoGenericRepository data.GenericRepository[*productmodels.Product]
	tracer                 tracing.AppTracer
}

func NewMongoProductRepository(
	log logger.Logger,
	db *mongo.Client,
	mongoOptions *mongodb.MongoOptions,
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) data2.ProductRepository {
	mongoRepo := repository.NewGenericMongoRepository[*productmodels.Product](
		db,
		mongoOptions.Database,
		productCollection,
		m,
	)

	return &mongoProductRepository{
		log:                    log,
		mongoGenericRepository: mongoRepo,
		tracer:                 tracer,
	}
}

func (p *mongoProductRepository) GetAllProducts(
	ctx context.Context,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*productmodels.Product], error) {
	ctx, span := p.tracer.Start(ctx, "mongoProductRepository.GetAllProducts")
	defer span.End()

	// https://www.mongodb.com/docs/drivers/go/current/fundamentals/crud/read-operations/query-document/
	result, err := p.mongoGenericRepository.GetAll(ctx, listQuery)
	if err != nil {
		return nil, utils2.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"error in the paginate",
			),
		)
	}

	p.log.Infow(
		"products loaded",
		logger.Fields{logFieldProductsResult: result},
	)

	span.SetAttributes(attribute.Object(logFieldProductsResult, result))

	return result, nil
}

func (p *mongoProductRepository) SearchProducts(
	ctx context.Context,
	searchText string,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*productmodels.Product], error) {
	ctx, span := p.tracer.Start(ctx, "mongoProductRepository.SearchProducts")
	span.SetAttributes(attribute2.String("SearchText", searchText))

	defer span.End()

	result, err := p.mongoGenericRepository.Search(ctx, searchText, listQuery)
	if err != nil {
		return nil, utils2.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"error in the paginate",
			),
		)
	}

	p.log.Infow(
		fmt.Sprintf(
			"products loaded for search term '%s'",
			searchText,
		),
		logger.Fields{logFieldProductsResult: result},
	)

	span.SetAttributes(attribute.Object(logFieldProductsResult, result))

	return result, nil
}

func (p *mongoProductRepository) GetProductByID(
	ctx context.Context,
	uuid string,
) (*productmodels.Product, error) {
	ctx, span := p.tracer.Start(ctx, "mongoProductRepository.GetProductById")
	span.SetAttributes(attribute2.String(logFieldID, uuid))

	defer span.End()

	id, err := uuid2.FromString(uuid)
	if err != nil {
		return nil, err
	}

	product, err := p.mongoGenericRepository.GetByID(ctx, id)
	if err != nil {
		return nil, utils2.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"can't find the product with id %s into the database.",
					uuid,
				),
			),
		)
	}

	span.SetAttributes(attribute.Object(logFieldProduct, product))

	p.log.Infow(
		fmt.Sprintf("product with id %s laoded", uuid),
		logger.Fields{logFieldProduct: product, logFieldID: uuid},
	)

	return product, nil
}

func (p *mongoProductRepository) GetProductByProductID(
	ctx context.Context,
	uuid string,
) (*productmodels.Product, error) {
	productID := uuid
	ctx, span := p.tracer.Start(
		ctx,
		"mongoProductRepository.GetProductByProductId",
	)
	span.SetAttributes(attribute2.String("ProductId", productID))

	defer span.End()

	product, err := p.mongoGenericRepository.FirstOrDefault(
		ctx,
		map[string]interface{}{"productId": uuid},
	)
	if err != nil {
		return nil, utils2.TraceStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"can't find the product with productId %s into the database.",
					uuid,
				),
			),
		)
	}

	span.SetAttributes(attribute.Object(logFieldProduct, product))

	p.log.Infow(
		fmt.Sprintf(
			"product with productId %s laoded",
			productID,
		),
		logger.Fields{logFieldProduct: product, "ProductId": uuid},
	)

	return product, nil
}

func (p *mongoProductRepository) CreateProduct(
	ctx context.Context,
	product *productmodels.Product,
) (*productmodels.Product, error) {
	ctx, span := p.tracer.Start(ctx, "mongoProductRepository.CreateProduct")
	defer span.End()

	err := p.mongoGenericRepository.Add(ctx, product)
	if err != nil {
		return nil, utils2.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"error in the inserting product into the database.",
			),
		)
	}

	span.SetAttributes(attribute.Object(logFieldProduct, product))

	p.log.Infow(
		fmt.Sprintf(
			"product with id '%s' created",
			product.ProductID,
		),
		logger.Fields{logFieldProduct: product, logFieldID: product.ProductID},
	)

	return product, nil
}

func (p *mongoProductRepository) UpdateProduct(
	ctx context.Context,
	updateProduct *productmodels.Product,
) (*productmodels.Product, error) {
	ctx, span := p.tracer.Start(ctx, "mongoProductRepository.UpdateProduct")
	defer span.End()

	err := p.mongoGenericRepository.Update(ctx, updateProduct)
	// https://www.mongodb.com/docs/manual/reference/method/db.collection.findOneAndUpdate/
	if err != nil {
		return nil, utils2.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"error in updating product with id %s into the database.",
					updateProduct.ProductID,
				),
			),
		)
	}

	span.SetAttributes(attribute.Object(logFieldProduct, updateProduct))
	p.log.Infow(
		fmt.Sprintf(
			"product with id '%s' updated",
			updateProduct.ProductID,
		),
		logger.Fields{logFieldProduct: updateProduct, logFieldID: updateProduct.ProductID},
	)

	return updateProduct, nil
}

func (p *mongoProductRepository) DeleteProductByID(
	ctx context.Context,
	uuid string,
) error {
	ctx, span := p.tracer.Start(ctx, "mongoProductRepository.DeleteProductByID")
	span.SetAttributes(attribute2.String(logFieldID, uuid))

	defer span.End()

	id, err := uuid2.FromString(uuid)
	if err != nil {
		return err
	}

	err = p.mongoGenericRepository.Delete(ctx, id)
	if err != nil {
		return utils2.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(err, fmt.Sprintf(
				"error in deleting product with id %s from the database.",
				uuid,
			)),
		)
	}

	p.log.Infow(
		fmt.Sprintf("product with id %s deleted", uuid),
		logger.Fields{logFieldProduct: uuid},
	)

	return nil
}
