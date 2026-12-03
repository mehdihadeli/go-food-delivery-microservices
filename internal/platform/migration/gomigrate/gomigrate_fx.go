package gomigrate

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/migration"
	"go.uber.org/fx"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
func Module() fx.Option {
	return fx.Module(
		"gomigratefx",
		mongoProviders(),
	)
}

func mongoProviders() fx.Option {
	return fx.Provide(
		migration.ProvideConfig,
		NewGoMigratorPostgres,
	)
}
