package productrepositories

import (
	"context"
	"fmt"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/data"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/attribute"
	utils2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/repository"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils"
	datamodels "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/data/datamodels"
	productmodels "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/models"
	data2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/productcontracts"
	uuid "github.com/satori/go.uuid"
	attribute2 "go.opentelemetry.io/otel/attribute"
	"gorm.io/gorm"
)

const (
	productLogField        = "Product"
	productsResultLogField = "ProductsResult"
	idLogField             = "Id"
)

type postgresProductRepository struct {
	log                   logger.Logger
	gormGenericRepository data.GenericRepository[*productmodels.Product]
	tracer                tracing.AppTracer
}

func NewPostgresProductRepository(
	log logger.Logger,
	db *gorm.DB,
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) data2.ProductRepository {
	gormRepository := repository.NewGenericGormRepositoryWithDataModel[*datamodels.ProductDataModel, *productmodels.Product](
		db,
		m,
	)

	return &postgresProductRepository{
		log:                   log,
		gormGenericRepository: gormRepository,
		tracer:                tracer,
	}
}

func (p *postgresProductRepository) GetAllProducts(
	ctx context.Context,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*productmodels.Product], error) {
	ctx, span := p.tracer.Start(ctx, "postgresProductRepository.GetAllProducts")
	defer span.End()

	result, err := p.gormGenericRepository.GetAll(ctx, listQuery)

	err = utils2.TraceStatusFromContext(
		ctx,
		errors.WrapIf(
			err,
			"error in the paginate",
		),
	)
	if err != nil {
		return nil, err
	}

	p.log.Infow(
		"products loaded",
		logger.Fields{productsResultLogField: result},
	)

	span.SetAttributes(attribute.Object(productsResultLogField, result))

	return result, nil
}

func (p *postgresProductRepository) SearchProducts(
	ctx context.Context,
	searchText string,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*productmodels.Product], error) {
	ctx, span := p.tracer.Start(ctx, "postgresProductRepository.SearchProducts")

	span.SetAttributes(attribute2.String("SearchText", searchText))
	defer span.End()

	result, err := p.gormGenericRepository.Search(ctx, searchText, listQuery)

	err = utils2.TraceStatusFromContext(
		ctx,
		errors.WrapIf(
			err,
			"error in the paginate",
		),
	)
	if err != nil {
		return nil, err
	}

	p.log.Infow(
		fmt.Sprintf(
			"products loaded for search term '%s'",
			searchText,
		),
		logger.Fields{productsResultLogField: result},
	)
	span.SetAttributes(attribute.Object(productsResultLogField, result))

	return result, nil
}

func (p *postgresProductRepository) GetProductByID(
	ctx context.Context,
	productID uuid.UUID,
) (*productmodels.Product, error) {
	ctx, span := p.tracer.Start(ctx, "postgresProductRepository.GetProductByID")

	span.SetAttributes(attribute2.String(idLogField, productID.String()))
	defer span.End()

	product, err := p.gormGenericRepository.GetByID(ctx, productID)

	err = utils2.TraceStatusFromSpan(
		span,
		errors.WrapIf(
			err,
			fmt.Sprintf(
				"can't find the product with id %s into the database.",
				productID,
			),
		),
	)
	if err != nil {
		return nil, err
	}

	span.SetAttributes(attribute.Object(productLogField, product))
	p.log.Infow(
		fmt.Sprintf(
			"product with id %s laoded",
			productID.String(),
		),
		logger.Fields{productLogField: product, idLogField: productID},
	)

	return product, nil
}

func (p *postgresProductRepository) CreateProduct(
	ctx context.Context,
	product *productmodels.Product,
) (*productmodels.Product, error) {
	ctx, span := p.tracer.Start(ctx, "postgresProductRepository.CreateProduct")
	defer span.End()

	err := p.gormGenericRepository.Add(ctx, product)

	err = utils2.TraceStatusFromSpan(
		span,
		errors.WrapIf(
			err,
			"error in the inserting product into the database.",
		),
	)
	if err != nil {
		return nil, err
	}

	span.SetAttributes(attribute.Object(productLogField, product))
	p.log.Infow(
		fmt.Sprintf(
			"product with id '%s' created",
			product.ID,
		),
		logger.Fields{productLogField: product, idLogField: product.ID},
	)

	return product, nil
}

func (p *postgresProductRepository) UpdateProduct(
	ctx context.Context,
	updateProduct *productmodels.Product,
) (*productmodels.Product, error) {
	ctx, span := p.tracer.Start(ctx, "postgresProductRepository.UpdateProduct")
	defer span.End()

	err := p.gormGenericRepository.Update(ctx, updateProduct)

	err = utils2.TraceStatusFromSpan(
		span,
		errors.WrapIf(
			err,
			fmt.Sprintf(
				"error in updating product with id %s into the database.",
				updateProduct.ID,
			),
		),
	)
	if err != nil {
		return nil, err
	}

	span.SetAttributes(attribute.Object(productLogField, updateProduct))
	p.log.Infow(
		fmt.Sprintf(
			"product with id '%s' updated",
			updateProduct.ID,
		),
		logger.Fields{
			productLogField: updateProduct,
			idLogField:      updateProduct.ID,
		},
	)

	return updateProduct, nil
}

func (p *postgresProductRepository) DeleteProductByID(
	ctx context.Context,
	productID uuid.UUID,
) error {
	ctx, span := p.tracer.Start(ctx, "postgresProductRepository.UpdateProduct")

	span.SetAttributes(attribute2.String(idLogField, productID.String()))
	defer span.End()

	err := p.gormGenericRepository.Delete(ctx, productID)

	err = utils2.TraceStatusFromSpan(span, errors.WrapIf(err, fmt.Sprintf(
		"error in the deleting product with id %s into the database.",
		productID,
	)))
	if err != nil {
		return err
	}

	p.log.Infow(
		fmt.Sprintf(
			"product with id %s deleted",
			productID,
		),
		logger.Fields{productLogField: productID},
	)

	return nil
}
