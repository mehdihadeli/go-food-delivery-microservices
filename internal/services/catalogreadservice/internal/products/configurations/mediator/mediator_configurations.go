package productmediator

import (
	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	createProductV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/creatingproduct/v1"
	deleteProductCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/deletingproduct/v1"
	getProductByIDV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/gettingproductbyid/v1"
	getProductsV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/gettingproducts/v1"
	searchProductsV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/searchingproduct/v1"
	updateProductCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/updatingproduct/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"
	"github.com/mehdihadeli/go-mediatr"
)

func ConfigProductsMediator(
	logger logger.Logger,
	mongoProductRepository productcontracts.ProductRepository,
	cacheProductRepository productcontracts.ProductCacheRepository,
	tracer tracing.AppTracer,
	m *mapper.Mapper,
) error {
	err := mediatr.RegisterRequestHandler[*createProductV1.CreateProduct, *createProductV1.CreateProductResponseDto](
		createProductV1.NewCreateProductHandler(
			logger,
			mongoProductRepository,
			cacheProductRepository,
			tracer,
		),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*deleteProductCommandV1.DeleteProduct, *mediatr.Unit](
		deleteProductCommandV1.NewDeleteProductHandler(
			logger,
			mongoProductRepository,
			cacheProductRepository,
			tracer,
		),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*updateProductCommandV1.UpdateProduct, *mediatr.Unit](
		updateProductCommandV1.NewUpdateProductHandler(
			logger,
			mongoProductRepository,
			cacheProductRepository,
			tracer,
		),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*getProductsV1.GetProducts, *getProductsV1.GetProductsResponseDto](
		getProductsV1.NewGetProductsHandler(logger, mongoProductRepository, tracer, m),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*searchProductsV1.SearchProducts, *searchProductsV1.SearchProductsResponseDto](
		searchProductsV1.NewSearchProductsHandler(
			logger,
			mongoProductRepository,
			tracer,
			m,
		),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*getProductByIDV1.GetProductByID, *getProductByIDV1.GetProductByIDResponseDto](
		getProductByIDV1.NewGetProductByIDHandler(
			logger,
			mongoProductRepository,
			cacheProductRepository,
			tracer,
			m,
		),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	return nil
}
