package postgres

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"go.uber.org/fx"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
func Module() fx.Option {
	return fx.Module("postgrespxgfx",
		fx.Provide(NewPgx, provideConfig),
		fx.Invoke(registerHooks),
	)
}

func registerHooks(lc fx.Lifecycle, pgxClient *Pgx, log logger.Logger) {
	lc.Append(fx.Hook{
		OnStop: func(_ context.Context) error {
			pgxClient.Close()
			log.Info("Pgx postgres connection closed gracefully")

			return nil
		},
	})
}
