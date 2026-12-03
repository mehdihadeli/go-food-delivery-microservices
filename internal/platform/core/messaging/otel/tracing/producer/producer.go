package producer

import (
	"context"
	"fmt"
	"time"

	"emperror.dev/errors"
	messageHeader "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/messageheader"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/constants"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/baggage"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
)

// https://devandchill.com/posts/2021/12/go-step-by-step-guide-for-implementing-tracing-on-a-microservices-architecture-2/2/
// https://github.com/open-telemetry/opentelemetry-go-contrib/blob/v0.12.0/instrumentation/github.com/Shopify/sarama/otelsarama/producer.go
// https://opentelemetry.io/docs/reference/specification/trace/semantic_conventions/messaging/
// https://opentelemetry.io/docs/instrumentation/go/manual/#semantic-attributes
// https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/trace/semantic_conventions/messaging.md#messaging-attributes
// https://trstringer.com/otel-part5-propagation/

func StartProducerSpan(
	ctx context.Context,
	message types.IMessage,
	meta *metadata.Metadata,
	payload string,
	producerTracingOptions *TracingOptions,
) (context.Context, trace.Span, error) {
	ctx, err := addAfterBaggage(ctx, message, meta)
	if err != nil {
		return ctx, nil, errors.WrapIf(err, "failed to add baggage to producer context")
	}

	// If there's a span context in the message, use that as the parent context.
	// extracts the tracing from the header and puts it into the context
	carrier := tracing.NewMessageCarrier(meta)
	parentSpanContext := otel.GetTextMapPropagator().Extract(ctx, carrier)

	opts := getTraceOptions(meta, message, payload, producerTracingOptions)

	// https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/trace/semantic_conventions/messaging.md#span-name
	// SpanName = Destination ShortTypeName + Operation ShortTypeName
	ctx, span := tracing.MessagingTracer().Start(
		parentSpanContext,
		fmt.Sprintf("%s %s", producerTracingOptions.Destination, "send"),
		opts...)

	span.AddEvent(
		fmt.Sprintf(
			"start publishing message '%s' to the broker",
			messageHeader.GetMessageName(*meta),
		),
	)

	// Injects current span context, so consumers can use it to propagate span.
	// injects the tracing from the context into the header map
	otel.GetTextMapPropagator().Inject(ctx, carrier)

	// we don't want next trace (AfterProduce) becomes child of this span, so we should not use new ctx for (AfterProducer) span. if already exists a span on ctx next span will be a child of that span
	return ctx, span, nil
}

func FinishProducerSpan(span trace.Span, err error) error {
	messageName := utils.GetSpanAttribute(
		span,
		tracing.MessageName,
	).Value.AsString()

	if err != nil {
		span.AddEvent(
			fmt.Sprintf(
				"failed to publish message '%s' to the broker",
				messageName,
			),
		)
		err = utils.TraceErrStatusFromSpan(span, err)
	}

	span.SetAttributes(
		attribute.Key(constants.TraceID).
			String(span.SpanContext().TraceID().String()),
		attribute.Key(constants.SpanID).
			String(span.SpanContext().SpanID().String()), // current span id
	)

	span.AddEvent(
		fmt.Sprintf(
			"message '%s' published to the broker successfully",
			messageName,
		),
	)
	span.End()

	return err
}

func getTraceOptions(
	meta *metadata.Metadata,
	message types.IMessage,
	payload string,
	producerTracingOptions *TracingOptions,
) []trace.SpanStartOption {
	correlationID := messageHeader.GetCorrelationID(*meta)

	// https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/trace/semantic_conventions/messaging.md#topic-with-multiple-consumers
	// https://github.com/open-telemetry/opentelemetry-specification/blob/main/specification/trace/semantic_conventions/messaging.md#batch-receiving
	attrs := []attribute.KeyValue{
		semconv.MessageIDKey.String(message.GeMessageID()),
		semconv.MessagingMessageConversationID(correlationID),
		attribute.Key(tracing.MessageType).
			String(message.GetMessageTypeName()),
		attribute.Key(tracing.MessageName).
			String(messageHeader.GetMessageName(*meta)),
		attribute.Key(tracing.Payload).String(payload),
		attribute.String(tracing.Headers, meta.ToJSON()),
		attribute.Key(constants.Timestamp).Int64(time.Now().UnixMilli()),
		semconv.MessagingDestinationName(producerTracingOptions.Destination),
		semconv.MessagingSystemKey.String(
			producerTracingOptions.MessagingSystem,
		),
		semconv.MessagingOperationKey.String("send"),
	}

	if len(producerTracingOptions.OtherAttributes) > 0 {
		attrs = append(attrs, producerTracingOptions.OtherAttributes...)
	}

	opts := []trace.SpanStartOption{
		trace.WithAttributes(attrs...),
		trace.WithSpanKind(trace.SpanKindProducer),
	}

	return opts
}

func addAfterBaggage(
	ctx context.Context,
	message types.IMessage,
	meta *metadata.Metadata,
) (context.Context, error) {
	correlationID := messageHeader.GetCorrelationID(*meta)

	correlationIDBag, err := baggage.NewMember(
		string(semconv.MessagingMessageConversationIDKey),
		correlationID,
	)
	if err != nil {
		return ctx, errors.WrapIf(err, "failed to create correlation id baggage member")
	}

	messageIDBag, err := baggage.NewMember(
		string(semconv.MessageIDKey),
		message.GeMessageID(),
	)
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
