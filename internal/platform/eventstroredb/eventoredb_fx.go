package eventstroredb

import (
	"context"

	"github.com/EventStore/EventStore-Client-Go/esdb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"go.uber.org/fx"
)

// ModuleFunc provided to fxlog
// https://uber-go.github.io/fx/modules.html
func ModuleFunc(projectionBuilderConstructor interface{}) fx.Option {
	return fx.Module(
		"eventstoredbfx",
		fx.Provide(projectionBuilderConstructor),
		eventstoreProviders(),
		eventstoreInvokes(),
	)
}

// eventstoreProviders: order is not important in provide.
// provide can have parameter and will resolve if registered.
// it executes its func only if it is requested.
func eventstoreProviders() fx.Option {
	return fx.Options(fx.Provide(
		config.ProvideConfig,
		NewEsdbSerializer,
		NewEventStoreDB,
		NewEventStoreDbEventStore,
		NewEsdbSubscriptionCheckpointRepository,
		NewEsdbSubscriptionAllWorker,
	))
}

// eventstoreInvokes: invokes always execute its func compare to provides that only run when we request for them.
// return value will be discarded and can not be provided.
func eventstoreInvokes() fx.Option {
	return fx.Options(fx.Invoke(registerHooks))
}

// we don't want to register any dependencies here, its func body should execute always even we don't request for that, so we should use `invoke`.
func registerHooks(
	lc fx.Lifecycle,
	worker EsdbSubscriptionAllWorker,
	log logger.Logger,
	cfg *config.EventStoreDbOptions,
) {
	lifetimeCtx := context.Background()

	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			// https://github.com/uber-go/fx/blob/v1.20.0/app.go#L573
			// this ctx is just for startup dependencies setup and OnStart callbacks, and it has short timeout 15s, and it is not alive in whole lifetime app
			// if we need an app context which is alive until the app context done we should create it manually here
			go func() {
				option := &EventStoreDBSubscriptionToAllOptions{
					FilterOptions: &esdb.SubscriptionFilter{
						Type:     esdb.StreamFilterType,
						Prefixes: cfg.Subscription.Prefix,
					},
					SubscriptionID: cfg.Subscription.SubscriptionID,
					// the subscription also receives events this service does not own
					// (system events, other bounded contexts); skipping those keeps the
					// projection worker alive instead of failing the whole subscription.
					IgnoreDeserializationErrors: true,
				}
				if err := worker.SubscribeAll(lifetimeCtx, option); err != nil {
					log.Errorf(
						"(worker.SubscribeAll) error in running esdb subscription worker: {%v}",
						err,
					)

					return
				}
			}()

			log.Info("esdb subscription worker is listening.")

			return nil
		},
		OnStop: func(_ context.Context) error {
			return nil
		},
	})
}
