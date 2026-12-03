package producer

import "go.opentelemetry.io/otel/attribute"

type TracingOptions struct {
	MessagingSystem string
	DestinationKind string
	Destination     string
	OtherAttributes []attribute.KeyValue
}
