package catalogsinfrastructure

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	loggingpipelines "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/pipelines"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/metrics"
	metricspipelines "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/metrics/mediatr/pipelines"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	tracingpipelines "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/mediatr/pipelines"

	"github.com/mehdihadeli/go-mediatr"
)

type InfrastructureConfigurator struct {
	contracts.Application
}

func NewInfrastructureConfigurator(
	app contracts.Application,
) *InfrastructureConfigurator {
	return &InfrastructureConfigurator{
		Application: app,
	}
}

func (ic *InfrastructureConfigurator) ConfigInfrastructures() {
	ic.ResolveFunc(
		func(l logger.Logger, tracer tracing.AppTracer, metrics metrics.AppMetrics) error {
			err := mediatr.RegisterRequestPipelineBehaviors(
				loggingpipelines.NewMediatorLoggingPipeline(l),
				tracingpipelines.NewMediatorTracingPipeline(
					tracer,
					tracingpipelines.WithLogger(l),
				),
				metricspipelines.NewMediatorMetricsPipeline(
					metrics,
					metricspipelines.WithLogger(l),
				),
			)

			return err
		},
	)
}
