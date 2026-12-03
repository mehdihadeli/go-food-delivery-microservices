package app

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/configurations/catalogs"
	"go.uber.org/fx"
)

type CatalogsWriteApplication struct {
	*catalogs.ServiceConfigurator
}

func NewCatalogsWriteApplication(
	providers []interface{},
	decorates []interface{},
	options []fx.Option,
	appLogger logger.Logger,
	env environment.Environment,
) *CatalogsWriteApplication {
	app := fxapp.NewApplication(providers, decorates, options, appLogger, env)

	return &CatalogsWriteApplication{
		ServiceConfigurator: catalogs.NewCatalogsServiceConfigurator(app),
	}
}
