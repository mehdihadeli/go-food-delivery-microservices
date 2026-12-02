package productmediator

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	createProductDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/creatingproduct/v1"
	v1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/creatingproduct/v1"
	deleteProductCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/deletingproduct/v1"
	getProductByIdDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/gettingproductbyid/v1"
	getProductByIdQueryV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/gettingproductbyid/v1"
	getProductsDtoV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/gettingproducts/v1"
	getProductsQueryV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/gettingproducts/v1"
	searchProductsDtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/searchingproduct/v1"
	searchProductsQueryV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/searchingproduct/v1"
	updateProductCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/updatingproduct/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-mediatr"
)

func ConfigProductsMediator(
	logger logger.Logger,
	mongoProductRepository productcontracts.ProductRepository,
	cacheProductRepository productcontracts.ProductCacheRepository,
	tracer tracing.AppTracer,
) error {
	err := mediatr.RegisterRequestHandler[*v1.CreateProduct, *createProductDtosV1.CreateProductResponseDto](
		v1.NewCreateProductHandler(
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

	err = mediatr.RegisterRequestHandler[*getProductsQueryV1.GetProducts, *getProductsDtoV1.GetProductsResponseDto](
		getProductsQueryV1.NewGetProductsHandler(logger, mongoProductRepository, tracer),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*searchProductsQueryV1.SearchProducts, *searchProductsDtosV1.SearchProductsResponseDto](
		searchProductsQueryV1.NewSearchProductsHandler(
			logger,
			mongoProductRepository,
			tracer,
		),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	err = mediatr.RegisterRequestHandler[*getProductByIdQueryV1.GetProductById, *getProductByIdDtosV1.GetProductByIdResponseDto](
		getProductByIdQueryV1.NewGetProductByIdHandler(
			logger,
			mongoProductRepository,
			cacheProductRepository,
			tracer,
		),
	)
	if err != nil {
		return errors.WrapIf(err, "error while registering handlers in the mediator")
	}

	return nil
}
