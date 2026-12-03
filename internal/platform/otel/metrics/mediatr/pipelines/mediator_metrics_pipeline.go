package pipelines

import (
	"context"
	"fmt"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/cqrs"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/events"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/constants/telemetrytags"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/metrics"
	customAttribute "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/attribute"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	"github.com/mehdihadeli/go-mediatr"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

type mediatorMetricsPipeline struct {
	config *config
	meter  metrics.AppMetrics
}

func NewMediatorMetricsPipeline(
	appMetrics metrics.AppMetrics,
	opts ...Option,
) mediatr.PipelineBehavior {
	cfg := newDefaultConfig()
	for _, opt := range opts {
		opt.apply(cfg)
	}

	return &mediatorMetricsPipeline{
		config: cfg,
		meter:  appMetrics,
	}
}

func (r *mediatorMetricsPipeline) Handle(
	ctx context.Context,
	request interface{},
	next mediatr.RequestHandlerFunc,
) (interface{}, error) {
	payloadSnakeTypeName := typemapper.GetSnakeTypeName(request)
	typeName := typemapper.GetTypeName(request)

	nameTag, typeNameTag, payloadTag, resultSnakeTypeNameTag, resultTag := requestTags(request)

	successRequestsCounter, err := r.meter.Int64Counter(
		fmt.Sprintf("%s.success_total", payloadSnakeTypeName),
		metric.WithUnit("count"),
		metric.WithDescription(
			fmt.Sprintf(
				"Measures the number of success '%s' (%s)",
				payloadSnakeTypeName,
				typeName,
			),
		),
	)
	if err != nil {
		return nil, err
	}

	failedRequestsCounter, err := r.meter.Int64Counter(
		fmt.Sprintf("%s.failed_total", payloadSnakeTypeName),
		metric.WithUnit("count"),
		metric.WithDescription(
			fmt.Sprintf(
				"Measures the number of failed '%s' (%s)",
				payloadSnakeTypeName,
				typeName,
			),
		),
	)
	if err != nil {
		return nil, err
	}

	totalRequestsCounter, err := r.meter.Int64Counter(
		fmt.Sprintf("%s.total", payloadSnakeTypeName),
		metric.WithUnit("count"),
		metric.WithDescription(
			fmt.Sprintf(
				"Measures the total number of '%s' (%s)",
				payloadSnakeTypeName,
				typeName,
			),
		),
	)
	if err != nil {
		return nil, err
	}

	durationValueRecorder, err := r.meter.Int64Histogram(
		fmt.Sprintf("%s.duration", payloadSnakeTypeName),
		metric.WithUnit("ms"),
		metric.WithDescription(
			fmt.Sprintf(
				"Measures the duration of '%s' (%s)",
				payloadSnakeTypeName,
				typeName,
			),
		),
	)
	if err != nil {
		return nil, err
	}

	// Start recording the duration
	startTime := time.Now()

	response, err := next(ctx)

	// Calculate the duration
	duration := time.Since(startTime).Milliseconds()

	// response will be nil if we have an error
	responseSnakeName := typemapper.GetSnakeTypeName(response)

	opt := metric.WithAttributes(
		attribute.String(nameTag, payloadSnakeTypeName),
		attribute.String(typeNameTag, typeName),
		customAttribute.Object(payloadTag, request),
		attribute.String(resultSnakeTypeNameTag, responseSnakeName),
		customAttribute.Object(resultTag, response),
	)

	// Record metrics
	totalRequestsCounter.Add(ctx, 1, opt)

	if err == nil {
		successRequestsCounter.Add(ctx, 1, opt)
	} else {
		failedRequestsCounter.Add(ctx, 1, opt)
	}

	durationValueRecorder.Record(ctx, duration, opt)

	return response, err
}

func requestTags(request interface{}) (nameTag, typeNameTag, payloadTag, resultSnakeTypeNameTag, resultTag string) {
	app := telemetrytags.App()
	nameTag = app.RequestName
	typeNameTag = app.RequestType
	payloadTag = app.Request
	resultSnakeTypeNameTag = app.RequestResultName
	resultTag = app.RequestResult

	switch {
	case cqrs.IsCommand(request):
		nameTag = app.CommandName
		typeNameTag = app.CommandType
		payloadTag = app.Command
		resultSnakeTypeNameTag = app.CommandResultName
		resultTag = app.CommandResult
	case cqrs.IsQuery(request):
		nameTag = app.QueryName
		typeNameTag = app.QueryType
		payloadTag = app.Query
		resultSnakeTypeNameTag = app.QueryResultName
		resultTag = app.QueryResult
	case events.IsEvent(request):
		nameTag = app.EventName
		typeNameTag = app.EventType
		payloadTag = app.Event
		resultSnakeTypeNameTag = app.EventResultName
		resultTag = app.EventResult
	}

	return nameTag, typeNameTag, payloadTag, resultSnakeTypeNameTag, resultTag
}
