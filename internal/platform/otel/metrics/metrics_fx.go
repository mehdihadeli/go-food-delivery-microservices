package metrics

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"go.opentelemetry.io/contrib/instrumentation/host"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/metric"
	"go.uber.org/fx"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
func Module() fx.Option {
	return fx.Module(
		"otelmetrixfx",
		metricsProviders(),
		metricsInvokes(),
	)
}

func metricsProviders() fx.Option {
	return fx.Options(fx.Provide(
		ProvideMetricsConfig,
		NewOtelMetrics,
		fx.Annotate(
			provideMeter,
			fx.ParamTags(`optional:"true"`),
			fx.As(new(AppMetrics)),
			fx.As(new(metric.Meter))),
	))
}

func metricsInvokes() fx.Option {
	return fx.Options(
		fx.Invoke(registerHooks),
		fx.Invoke(func(m *OtelMetrics, server contracts.EchoHTTPServer) {
			m.RegisterMetricsEndpoint(server)
		}),
	)
}

func provideMeter(otelMetrics *OtelMetrics) AppMetrics {
	return otelMetrics.appMetrics
}

// we don't want to register any dependencies here, its func body should execute always even we don't request for that, so we should use `invoke`.
func registerHooks(
	lc fx.Lifecycle,
	metrics *OtelMetrics,
	log logger.Logger,
) {
	lc.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			if metrics.appMetrics == nil {
				return nil
			}

			if metrics.config.EnableHostMetrics {
				// https://github.com/open-telemetry/opentelemetry-go-contrib/tree/main/instrumentation/host
				// we changed default meter provider in metrics setup
				log.Info("Starting host instrumentation:")

				err := host.Start(
					host.WithMeterProvider(otel.GetMeterProvider()),
				)
				if err != nil {
					log.Errorf(
						"error starting host instrumentation: %s",
						err,
					)
				}
			}

			return nil
		},
		OnStop: func(ctx context.Context) error {
			if metrics.appMetrics == nil {
				return nil
			}

			if err := metrics.Shutdown(ctx); err != nil {
				log.Errorf(
					"error in shutting down metrics provider: %v",
					err,
				)
			} else {
				log.Info("metrics provider shutdown gracefully")
			}

			return nil
		},
	})
}
