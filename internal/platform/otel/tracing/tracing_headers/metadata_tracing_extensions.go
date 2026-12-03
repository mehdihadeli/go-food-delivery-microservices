package tracingHeaders

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
)

func GetTracingTraceID(m metadata.Metadata) string {
	return m.GetString(TraceID)
}

func GetTracingParentSpanID(m metadata.Metadata) string {
	return m.GetString(ParentSpanID)
}

func GetTracingTraceparent(m metadata.Metadata) string {
	return m.GetString(Traceparent)
}
