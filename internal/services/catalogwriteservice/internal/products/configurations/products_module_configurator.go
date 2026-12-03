package productconfigurations

import (
	fxcontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	grpcServer "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc"
	productendpoints "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/configurations/endpoints"
	productmappings "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/configurations/mappings"
	productmediator "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/configurations/mediator"
	productgrpc "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/grpc"
	productsservice "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/grpc/genproto"
	googleGrpc "google.golang.org/grpc"
)

type ProductsModuleConfigurator struct {
	fxcontracts.Application
}

func NewProductsModuleConfigurator(
	fxapp fxcontracts.Application,
) *ProductsModuleConfigurator {
	return &ProductsModuleConfigurator{
		Application: fxapp,
	}
}

func (c *ProductsModuleConfigurator) ConfigureProductsModule() error {
	// config products mappings
	c.ResolveFunc(productmappings.ConfigureProductsMappings)

	// register products request handler on mediator
	c.ResolveFuncWithParamTag(
		productmediator.RegisterMediatorHandlers,
		`group:"product-handlers"`,
	)

	return nil
}

func (c *ProductsModuleConfigurator) MapProductsEndpoints() error {
	// config endpoints
	c.ResolveFuncWithParamTag(
		productendpoints.RegisterEndpoints,
		`group:"product-routes"`,
	)

	// config Products Grpc Endpoints
	c.ResolveFunc(
		func(catalogsGrpcServer grpcServer.Server, grpcService *productgrpc.ServiceServer) error {
			catalogsGrpcServer.GrpcServiceBuilder().
				RegisterRoutes(func(server *googleGrpc.Server) {
					productsservice.RegisterProductsServiceServer(
						server,
						grpcService,
					)
				})

			return nil
		},
	)

	return nil
}
