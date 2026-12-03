package rabbitmq

import (
	"context"
	"time"

	bus2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/bus"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/producer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/health/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/bus"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/config"
	rabbitmqconsumer "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/consumer"
	rabbitmqproducer "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/producer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/types"
	"go.uber.org/fx"
)

const shutdownTimeout = 5 * time.Second

// ModuleFunc provided to fxlog
// https://uber-go.github.io/fx/modules.html
func ModuleFunc(rabbitMQConfigurationConstructor interface{}) fx.Option {
	return fx.Module(
		"rabbitmqfx",
		fx.Provide(rabbitMQConfigurationConstructor),
		rabbitmqProviders(),
		rabbitmqInvokes(),
	)
}

// - order is not important in provide
// - provide can have parameter and will resolve if registered
// - execute its func only if it requested.
func rabbitmqProviders() fx.Option {
	return fx.Options(
		fx.Provide(config.ProvideConfig),
		fx.Provide(types.NewRabbitMQConnection),
		fx.Provide(fx.Annotate(
			bus.NewRabbitmqBus,
			fx.ParamTags(``, ``, ``, `optional:"true"`),
			fx.As(new(producer.Producer)),
			fx.As(new(bus2.Bus)),
			fx.As(new(bus.RabbitmqBus)),
		)),
		fx.Provide(rabbitmqconsumer.NewConsumerFactory),
		fx.Provide(rabbitmqproducer.NewProducerFactory),
		fx.Provide(fx.Annotate(
			NewRabbitMQHealthChecker,
			fx.As(new(contracts.Health)),
			fx.ResultTags(`group:"healths"`),
		)),
	)
}

// - execute after registering all of our provided
// - they execute by their orders
// - invokes always execute its func compare to provides that only run when we request for them.
// - return value will be discarded and can not be provided.
func rabbitmqInvokes() fx.Option {
	return fx.Options(
		fx.Invoke(registerHooks),
	)
}

// we don't want to register any dependencies here, its func body should execute always even we don't request for that, so we should use `invoke`.
func registerHooks(
	lc fx.Lifecycle,
	rabbitmqBus bus.RabbitmqBus,
	rabbitmqOptions *config.RabbitmqOptions,
	appLogger logger.Logger,
) {
	if !rabbitmqOptions.AutoStart {
		return
	}

	lifeTimeCtx := context.Background()

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			// https://github.com/uber-go/fx/blob/v1.20.0/app.go#L573
			// this ctx is just for startup dependencies setup and OnStart callbacks, and it has short timeout 15s, and it is not alive in whole lifetime app
			// if we need an app context which is alive until the app context done we should create it manually here
			go func() {
				// if (ctx.Err() == nil), context not canceled or deadlined
				if err := rabbitmqBus.Start(lifeTimeCtx); err != nil {
					appLogger.Errorf(
						"(bus.Start) error in running rabbitmq server: {%v}",
						err,
					)

					return
				}
			}()

			appLogger.Info("rabbitmq is listening.")

			return nil
		},
		OnStop: func(_ context.Context) error {
			// https://github.com/uber-go/fx/blob/v1.20.0/app.go#L573
			// this ctx is just for stopping callbacks or OnStop callbacks, and it has short timeout 15s, and it is not alive in whole lifetime app
			if err := rabbitmqBus.Stop(); err != nil {
				appLogger.Errorf("error shutting down rabbitmq server: %v", err)
			} else {
				appLogger.Info("rabbitmq server shutdown gracefully")
			}

			_, cancel := context.WithTimeout(lifeTimeCtx, shutdownTimeout)
			defer cancel()

			return nil
		},
	})
}
