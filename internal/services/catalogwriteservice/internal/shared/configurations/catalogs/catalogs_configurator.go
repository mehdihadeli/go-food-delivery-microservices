package catalogs

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	echocontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/contracts"
	migrationcontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/migration/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/config"
	productconfigurations "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/configurations"
	catalogsinfrastructure "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/configurations/catalogs/infrastructure"
	"gorm.io/gorm"
)

type ServiceConfigurator struct {
	contracts.Application
	infrastructureConfigurator *catalogsinfrastructure.InfrastructureConfigurator
	productsModuleConfigurator *productconfigurations.ProductsModuleConfigurator
}

func NewCatalogsServiceConfigurator(
	app contracts.Application,
) *ServiceConfigurator {
	infraConfigurator := catalogsinfrastructure.NewInfrastructureConfigurator(app)
	productModuleConfigurator := productconfigurations.NewProductsModuleConfigurator(
		app,
	)

	return &ServiceConfigurator{
		Application:                app,
		infrastructureConfigurator: infraConfigurator,
		productsModuleConfigurator: productModuleConfigurator,
	}
}

func (ic *ServiceConfigurator) ConfigureCatalogs() error {
	// Infrastructure
	ic.infrastructureConfigurator.ConfigInfrastructures()

	// Modules
	// Product module
	err := ic.productsModuleConfigurator.ConfigureProductsModule()
	if err != nil {
		return err
	}

	// Shared
	// Catalogs configurations
	ic.ResolveFunc(
		func(db *gorm.DB, postgresMigrationRunner migrationcontracts.PostgresMigrationRunner) error {
			err := ic.migrateCatalogs(postgresMigrationRunner)
			if err != nil {
				return err
			}

			if ic.Environment() != environment.Test {
				err = ic.seedCatalogs(db)
				if err != nil {
					return err
				}
			}

			return nil
		},
	)

	return nil
}

func (ic *ServiceConfigurator) MapCatalogsEndpoints() error {
	// Shared
	ic.ResolveFunc(
		func(catalogsServer echocontracts.EchoHTTPServer, options *config.AppOptions) error {
			catalogsServer.SetupDefaultMiddlewares()

			// config catalogs root endpoint
			catalogsServer.RouteBuilder().
				RegisterRoutes(func(e *echo.Echo) {
					e.GET("", func(ec echo.Context) error {
						return ec.String(
							http.StatusOK,
							fmt.Sprintf(
								"%s is running...",
								options.GetMicroserviceNameUpper(),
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
	err := ic.productsModuleConfigurator.MapProductsEndpoints()

	return err
}
