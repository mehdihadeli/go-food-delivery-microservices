package consumer

import (
	"context"
	"fmt"
	"time"

	"emperror.dev/errors"
	messageHeader "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/messageheader"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/constants"
	tracingHeaders "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/tracing_headers"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/baggage"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
)

// https://devandchill.com/posts/2021/12/go-step-by-step-guide-for-implementing-tracing-on-a-microservices-architecture-2/2/
// https://github.com/open-telemetry/opentelemetry-go-contrib/blob/e84d6d6575e3c3eabcf3204ac88550258673ed3c/instrumentation/github.com/Shopify/sarama/otelsarama/dispatcher.go
// https://opentelemetry.io/docs/reference/specification/trace/semantic_conventions/messaging/
// https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/trace/semantic_conventions/messaging.md#messaging-attributes
// https://opentelemetry.io/docs/instrumentation/go/manual/#semantic-attributes
// https://trstringer.com/otel-part5-propagation/

func StartConsumerSpan(
	ctx context.Context,
	meta *metadata.Metadata,
	payload string,
	consumerTracingOptions *TracingOptions,
) (context.Context, trace.Span, error) {
	ctx, err := addAfterBaggage(ctx, meta)
	if err != nil {
		return ctx, nil, errors.WrapIf(err, "failed to add baggage to consumer context")
	}

	// If there's a span context in the message, use that as the parent context.
	// extracts the tracing from the header and puts it into the context
	carrier := tracing.NewMessageCarrier(meta)
	parentSpanContext := otel.GetTextMapPropagator().Extract(ctx, carrier)

	opts := getTraceOptions(meta, payload, consumerTracingOptions)

	// https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/trace/semantic_conventions/messaging.md#span-name
	// SpanName = Destination ShortTypeName + Operation ShortTypeName
	ctx, span := tracing.MessagingTracer().Start(
		parentSpanContext,
		fmt.Sprintf("%s %s", consumerTracingOptions.Destination, "receive"),
		opts...)

	span.AddEvent(fmt.Sprintf("start consuming message '%s' from the broker", messageHeader.GetMessageName(*meta)))

	// Emulate Work loads
	time.Sleep(1 * time.Second)

	// we don't want next trace (AfterConsume) becomes child of this span, so we should not use new ctx for (AfterConsume) span. if already exists a span on ctx next span will be a child of that span
	return ctx, span, nil
}

func FinishConsumerSpan(span trace.Span, err error) error {
	messageName := utils.GetSpanAttribute(span, tracing.MessageName).Value.AsString()

	if err != nil {
		span.AddEvent(fmt.Sprintf("failed to consume message '%s' from the broker", messageName))
		err = utils.TraceErrStatusFromSpan(span, err)
	}

	span.SetAttributes(
		attribute.Key(constants.SpanID).String(span.SpanContext().SpanID().String()), // current span id
	)

	span.AddEvent(fmt.Sprintf("message '%s' consumed from the broker successfully", messageName))
	span.End()

	return err
}

func getTraceOptions(
	meta *metadata.Metadata,
	payload string,
	consumerTracingOptions *TracingOptions,
) []trace.SpanStartOption {
	correlationID := messageHeader.GetCorrelationID(*meta)

	// https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/trace/semantic_conventions/messaging.md#topic-with-multiple-consumers
	// https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/trace/semantic_conventions/messaging.md#batch-receiving
	attrs := []attribute.KeyValue{
		semconv.MessageIDKey.String(messageHeader.GetMessageID(*meta)),
		semconv.MessagingMessageConversationID(correlationID),
		semconv.MessagingOperationReceive,
		attribute.Key(constants.TraceID).String(tracingHeaders.GetTracingTraceID(*meta)),
		attribute.Key(constants.Traceparent).String(tracingHeaders.GetTracingTraceparent(*meta)),
		attribute.Key(constants.ParentSpanID).String(tracingHeaders.GetTracingParentSpanID(*meta)),
		attribute.Key(constants.Timestamp).Int64(time.Now().UnixMilli()),
		attribute.Key(tracing.MessageType).String(messageHeader.GetMessageType(*meta)),
		attribute.Key(tracing.MessageName).String(messageHeader.GetMessageName(*meta)),
		attribute.Key(tracing.Payload).String(payload),
		attribute.String(tracing.Headers, meta.ToJSON()),
		semconv.MessagingDestinationName(consumerTracingOptions.Destination),
		semconv.MessagingSystemKey.String(consumerTracingOptions.MessagingSystem),
	}

	if len(consumerTracingOptions.OtherAttributes) > 0 {
		attrs = append(attrs, consumerTracingOptions.OtherAttributes...)
	}

	opts := []trace.SpanStartOption{
		trace.WithAttributes(attrs...),
		trace.WithSpanKind(trace.SpanKindConsumer),
	}

	return opts
}

func addAfterBaggage(ctx context.Context, meta *metadata.Metadata) (context.Context, error) {
	correlationID := messageHeader.GetCorrelationID(*meta)

	correlationIDBag, err := baggage.NewMember(string(semconv.MessagingMessageConversationIDKey), correlationID)
	if err != nil {
		return ctx, errors.WrapIf(err, "failed to create correlation id baggage member")
	}

	messageIDBag, err := baggage.NewMember(string(semconv.MessageIDKey), messageHeader.GetMessageID(*meta))
	if err != nil {
		return ctx, errors.WrapIf(err, "failed to create message id baggage member")
	}

	b, err := baggage.New(correlationIDBag, messageIDBag)
	if err != nil {
		return ctx, errors.WrapIf(err, "failed to create baggage")
	}

	// new context including baggage
	return baggage.ContextWithBaggage(ctx, b), nil
}
