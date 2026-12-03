package postgresgorm

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/health/contracts"
	"go.uber.org/fx"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
func Module() fx.Option {
	return fx.Module(
		"gormpostgresfx",
		fx.Provide(
			provideConfig,
			NewGorm,
			NewSQLDB,

			fx.Annotate(
				NewGormHealthChecker,
				fx.As(new(contracts.Health)),
				fx.ResultTags(`group:"healths"`),
			),
		),
	)
}
