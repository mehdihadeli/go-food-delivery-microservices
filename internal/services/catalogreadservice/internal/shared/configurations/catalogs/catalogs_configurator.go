package catalogs

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	echocontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/config"
	productconfigurations "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/configurations"
	catalogsinfrastructure "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/configurations/catalogs/infrastructure"
)

type ServiceConfigurator struct {
	contracts.Application
	infrastructureConfigurator *catalogsinfrastructure.InfrastructureConfigurator
	productsModuleConfigurator *productconfigurations.ProductsModuleConfigurator
}

func NewServiceConfigurator(app contracts.Application) *ServiceConfigurator {
	infraConfigurator := catalogsinfrastructure.NewInfrastructureConfigurator(app)
	productModuleConfigurator := productconfigurations.NewProductsModuleConfigurator(app)

	return &ServiceConfigurator{
		Application:                app,
		infrastructureConfigurator: infraConfigurator,
		productsModuleConfigurator: productModuleConfigurator,
	}
}

func (ic *ServiceConfigurator) ConfigureCatalogs() {
	// Shared
	// Infrastructure
	ic.infrastructureConfigurator.ConfigInfrastructures()

	// Shared
	// Catalogs configurations

	// Modules
	// Product module
	ic.productsModuleConfigurator.ConfigureProductsModule()
}

func (ic *ServiceConfigurator) MapCatalogsEndpoints() {
	// Shared
	ic.ResolveFunc(
		func(catalogsServer echocontracts.EchoHTTPServer, cfg *config.Config) error {
			catalogsServer.SetupDefaultMiddlewares()

			// config catalogs root endpoint
			catalogsServer.RouteBuilder().
				RegisterRoutes(func(e *echo.Echo) {
					e.GET("", func(ec echo.Context) error {
						return ec.String(
							http.StatusOK,
							fmt.Sprintf(
								"%s is running...",
								cfg.AppOptions.GetMicroserviceNameUpper(),
							),
						)
					})
				})

			// config catalogs swagger
			ic.configSwagger(catalogsServer.RouteBuilder())

			return nil
		},
	)

	// Modules
	// Products CatalogsServiceModule endpoints
	ic.productsModuleConfigurator.MapProductsEndpoints()
}
