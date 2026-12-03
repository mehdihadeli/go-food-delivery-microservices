package tracing

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/fx"
)

func Module() fx.Option {
	return fx.Module(
		"oteltracingfx",
		tracingProviders(),
		tracingInvokes(),
	)
}

func tracingProviders() fx.Option {
	return fx.Options(fx.Provide(
		ProvideTracingConfig,
		NewOtelTracing,
		fx.Annotate(
			provideTracer,
			fx.ParamTags(`optional:"true"`),
			fx.As(new(AppTracer)),
			fx.As(new(trace.Tracer)),
		),
	))
}

func tracingInvokes() fx.Option {
	return fx.Options(
		fx.Invoke(registerHooks),
	)
}

func provideTracer(
	tracingOtel *OpenTelemetry,
) AppTracer {
	return tracingOtel.appTracer
}

// we don't want to register any dependencies here, its func body should execute always even we don't request for that, so we should use `invoke`.
func registerHooks(
	lc fx.Lifecycle,
	log logger.Logger,
	tracingOtel *OpenTelemetry,
) {
	lc.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			if err := tracingOtel.Shutdown(ctx); err != nil {
				log.Errorf("error in shutting down trace provider: %v", err)
			} else {
				log.Info("trace provider shutdown gracefully")
			}

			return nil
		},
	})
}
