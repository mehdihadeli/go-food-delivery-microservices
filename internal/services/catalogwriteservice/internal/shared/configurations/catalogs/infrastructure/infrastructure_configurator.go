package catalogsinfrastructure

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	loggingpipelines "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/pipelines"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/metrics"
	metricspipelines "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/metrics/mediatr/pipelines"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	tracingpipelines "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/mediatr/pipelines"
	postgrespipelines "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm/pipelines"
	validationpieline "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/validation/pipeline"

	"github.com/mehdihadeli/go-mediatr"
	"gorm.io/gorm"
)

type InfrastructureConfigurator struct {
	contracts.Application
}

func NewInfrastructureConfigurator(
	fxapp contracts.Application,
) *InfrastructureConfigurator {
	return &InfrastructureConfigurator{
		Application: fxapp,
	}
}

func (ic *InfrastructureConfigurator) ConfigInfrastructures() {
	ic.ResolveFunc(
		func(l logger.Logger, tracer tracing.AppTracer, metrics metrics.AppMetrics, db *gorm.DB) error {
			err := mediatr.RegisterRequestPipelineBehaviors(
				loggingpipelines.NewMediatorLoggingPipeline(l),
				validationpieline.NewMediatorValidationPipeline(l),
				tracingpipelines.NewMediatorTracingPipeline(
					tracer,
					tracingpipelines.WithLogger(l),
				),
				metricspipelines.NewMediatorMetricsPipeline(
					metrics,
					metricspipelines.WithLogger(l),
				),
				postgrespipelines.NewMediatorTransactionPipeline(l, db),
			)

			return err
		},
	)
}
