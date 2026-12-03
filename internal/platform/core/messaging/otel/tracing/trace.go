package tracing

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing"
	"go.opentelemetry.io/otel/trace"
)

// MessagingTracer returns the messaging tracer.
func MessagingTracer() trace.Tracer {
	return tracing.NewAppTracer(
		"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/messaging",
	) // instrumentation name
}
