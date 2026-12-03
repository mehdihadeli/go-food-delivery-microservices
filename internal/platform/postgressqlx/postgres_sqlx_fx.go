package postgressqlx

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"go.uber.org/fx"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
func Module() fx.Option {
	return fx.Module("postgressqlxfx",
		fx.Provide(NewSqlxConn, provideConfig),
		fx.Invoke(registerHooks),
	)
}

func registerHooks(lc fx.Lifecycle, pgxClient *Sqlx, log logger.Logger) {
	lc.Append(fx.Hook{
		OnStop: func(_ context.Context) error {
			pgxClient.Close()
			log.Info("Sqlx postgres connection closed gracefully")

			return nil
		},
	})
}
