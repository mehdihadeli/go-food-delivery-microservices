package grpc

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"go.uber.org/fx"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
func Module() fx.Option {
	return fx.Module(
		"grpcfx",
		grpcProviders(),
		grpcInvokes(),
	)
}

// - order is not important in provide
// - provide can have parameter and will resolve if registered
// - execute its func only if it requested.
func grpcProviders() fx.Option {
	return fx.Options(fx.Provide(
		config.ProvideConfig,
		// https://uber-go.github.io/fx/value-groups/consume.html#with-annotated-functions
		// https://uber-go.github.io/fx/annotate.html
		fx.Annotate(
			NewServer,
			fx.ParamTags(``, ``),
		),
		NewClient,
	))
}

// - execute after registering all of our provided
// - they execute by their orders
// - invokes always execute its func compare to provides that only run when we request for them.
// - return value will be discarded and can not be provided.
func grpcInvokes() fx.Option {
	return fx.Options(fx.Invoke(registerHooks))
}

// we don't want to register any dependencies here, its func body should execute always even we don't request for that, so we should use `invoke`.
func registerHooks(
	lc fx.Lifecycle,
	grpcServer Server,
	grpcClient Client,
	log logger.Logger,
	options *config.GrpcOptions,
) {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			// https://github.com/uber-go/fx/blob/v1.20.0/app.go#L573
			// this ctx is just for startup dependencies setup and OnStart callbacks, and it has short timeout 15s, and it is not alive in whole lifetime app
			// if we need an app context which is alive until the app context done we should create it manually here
			go func() {
				// if (ctx.Err() == nil), context not canceled or deadlined
				if err := grpcServer.RunGrpcServer(nil); err != nil {
					// do a fatal for going to OnStop process
					log.Fatalf(
						"(GrpcServer.RunGrpcServer) error in running server: {%v}",
						err,
					)
				}
			}()

			log.Infof(
				"%s is listening on Host:{%s} Grpc PORT: {%s}",
				options.Name,
				options.Host,
				options.Port,
			)

			return nil
		},
		OnStop: func(_ context.Context) error {
			// https://github.com/uber-go/fx/blob/v1.20.0/app.go#L573
			// this ctx is just for stopping callbacks or OnStop callbacks, and it has short timeout 15s, and it is not alive in whole lifetime app
			grpcServer.GracefulShutdown()
			log.Info("server shutdown gracefully")

			if err := grpcClient.Close(); err != nil {
				log.Errorf("error in closing grpc-client: %v", err)
			} else {
				log.Info("grpc-client closed gracefully")
			}

			return nil
		},
	})
}
