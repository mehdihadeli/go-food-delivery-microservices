package ordersconfigurations

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	echocontracts "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/config"
	orderconfigurations "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/configurations"
	ordersinfrastructure "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/configurations/orders/infrastructure"
)

type OrdersServiceConfigurator struct {
	contracts.Application
	infrastructureConfigurator *ordersinfrastructure.InfrastructureConfigurator
	ordersModuleConfigurator   *orderconfigurations.OrdersModuleConfigurator
}

func NewOrdersServiceConfigurator(
	app contracts.Application,
) *OrdersServiceConfigurator {
	infraConfigurator := ordersinfrastructure.NewInfrastructureConfigurator(app)
	ordersModuleConfigurator := orderconfigurations.NewOrdersModuleConfigurator(app)

	return &OrdersServiceConfigurator{
		Application:                app,
		infrastructureConfigurator: infraConfigurator,
		ordersModuleConfigurator:   ordersModuleConfigurator,
	}
}

func (ic *OrdersServiceConfigurator) ConfigureOrders() {
	// Shared
	// Infrastructure
	ic.infrastructureConfigurator.ConfigInfrastructures()

	// Shared
	// Orders service configurations

	// Modules
	// Order module
	ic.ordersModuleConfigurator.ConfigureOrdersModule()
}

func (ic *OrdersServiceConfigurator) MapOrdersEndpoints() {
	// Shared
	ic.ResolveFunc(
		func(ordersServer echocontracts.EchoHTTPServer, cfg *config.Config) error {
			ordersServer.SetupDefaultMiddlewares()

			// config orders root endpoint
			ordersServer.RouteBuilder().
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

			// config orders swagger
			ic.configSwagger(ordersServer.RouteBuilder())

			return nil
		},
	)

	// Modules
	// Orders Module endpoints
	ic.ordersModuleConfigurator.MapOrdersEndpoints()
}
