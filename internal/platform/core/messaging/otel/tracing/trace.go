package tracing

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"

	"go.opentelemetry.io/otel/trace"
)

var MessagingTracer trace.Tracer

func init() {
	MessagingTracer = tracing.NewAppTracer(
		"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/messaging",
	) // instrumentation name
}
