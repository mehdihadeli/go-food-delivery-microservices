package productconfigurations

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/web/route"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	logger2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/configurations/mappings"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/configurations/mediator"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/productcontracts"
)

type ProductsModuleConfigurator struct {
	contracts.Application
}

func NewProductsModuleConfigurator(
	app contracts.Application,
) *ProductsModuleConfigurator {
	return &ProductsModuleConfigurator{
		Application: app,
	}
}

func (c *ProductsModuleConfigurator) ConfigureProductsModule() {
	c.ResolveFunc(
		func(logger logger2.Logger, mongoRepository productcontracts.ProductRepository, cacheRepository productcontracts.ProductCacheRepository, tracer tracing.AppTracer) error {
			// config Products Mediators
			err := productmediator.ConfigProductsMediator(
				logger,
				mongoRepository,
				cacheRepository,
				tracer,
			)
			if err != nil {
				return err
			}

			// config Products Mappings
			err = productmappings.ConfigureProductsMappings()
			if err != nil {
				return err
			}
			return nil
		},
	)
}

func (c *ProductsModuleConfigurator) MapProductsEndpoints() {
	// config Products Http Endpoints
	c.ResolveFuncWithParamTag(func(endpoints []route.Endpoint) {
		for _, endpoint := range endpoints {
			endpoint.MapEndpoint()
		}
	}, `group:"product-routes"`,
	)
}
