package mongodb

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/health/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
var Module = fx.Module( //nolint:gochecknoglobals // fx modules are consumed as a package-level value by services.
	"mongofx",
	fx.Provide(
		provideConfig,
		NewMongoDB,
		fx.Annotate(
			NewMongoHealthChecker,
			fx.As(new(contracts.Health)),
			fx.ResultTags(`group:"healths"`),
		),
	),
	fx.Invoke(registerHooks),
)

func registerHooks(
	lc fx.Lifecycle,
	client *mongo.Client,
	appLogger logger.Logger,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			err := client.Ping(ctx, nil)
			if err != nil {
				appLogger.Error("failed to ping mongo", zap.Error(err))

				return err
			}

			appLogger.Info("successfully pinged mongo")

			return nil
		},
		OnStop: func(ctx context.Context) error {
			if err := client.Disconnect(ctx); err != nil {
				appLogger.Errorf("error in disconnecting mongo: %v", err)
			} else {
				appLogger.Info("mongo disconnected gracefully")
			}

			return nil
		},
	})
}
