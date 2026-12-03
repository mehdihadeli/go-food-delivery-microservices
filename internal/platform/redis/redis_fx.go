package redis

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/health/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/redis/go-redis/v9"
	"go.uber.org/fx"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
var Module = fx.Module( //nolint:gochecknoglobals // fx modules are consumed as a package-level value by services.
	"redisfx",
	fx.Provide(
		NewRedisClient,
		func(client *redis.Client) redis.UniversalClient {
			return client
		},
		fx.Annotate(
			NewRedisHealthChecker,
			fx.As(new(contracts.Health)),
			fx.ResultTags(`group:"healths"`),
		),
		provideConfig,
	),
	fx.Invoke(registerHooks),
)

func registerHooks(
	lc fx.Lifecycle,
	client redis.UniversalClient,
	appLogger logger.Logger,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			return client.Ping(ctx).Err()
		},
		OnStop: func(_ context.Context) error {
			if err := client.Close(); err != nil {
				appLogger.Errorf("error in closing redis: %v", err)
			} else {
				appLogger.Info("redis closed gracefully")
			}

			return nil
		},
	})
}
