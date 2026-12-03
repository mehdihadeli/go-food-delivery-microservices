package utils

import (
	"context"
	"fmt"
	"net/http"
	"reflect"

	"github.com/ahmetb/go-linq/v3"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
	grpcerrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/grpc/grpcErrors"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	problemdetails "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/problemdetails"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/constants/telemetrytags"
	errorUtils "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/utils/errorutils"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	trace2 "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/semconv/v1.20.0/httpconv"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

type traceContextKeyType int

const parentSpanKey traceContextKeyType = iota + 1

// HTTPTraceStatusFromSpan create an error span if we have an error and a successful span when error is nil.
func HTTPTraceStatusFromSpan(span trace.Span, err error) error {
	isError := err != nil

	if customErrors.IsCustomError(err) {
		httpError := problemdetails.ParseError(err)

		return HTTPTraceStatusFromSpanWithCode(
			span,
			err,
			httpError.GetStatus(),
		)
	}

	var (
		status      int
		code        codes.Code
		description = ""
	)

	if isError {
		status = http.StatusInternalServerError
		code = codes.Error
		description = err.Error()
	} else {
		status = http.StatusOK
		code = codes.Ok
	}

	span.SetStatus(code, description)
	span.SetAttributes(
		semconv.HTTPStatusCode(status),
	)

	if isError {
		stackTraceError := errorUtils.ErrorsWithStack(err)

		// https://opentelemetry.io/docs/instrumentation/go/manual/#record-errors
		span.SetAttributes(
			attribute.String(telemetrytags.Exceptions().Message, err.Error()),
			attribute.String(telemetrytags.Exceptions().Stacktrace, stackTraceError),
		)
		span.RecordError(err)
	}

	return err
}

func TraceStatusFromSpan(span trace.Span, err error) error {
	isError := err != nil

	var (
		code        codes.Code
		description = ""
	)

	if isError {
		code = codes.Error
		description = err.Error()
	} else {
		code = codes.Ok
	}

	span.SetStatus(code, description)

	if isError {
		stackTraceError := errorUtils.ErrorsWithStack(err)

		// https://opentelemetry.io/docs/instrumentation/go/manual/#record-errors
		span.SetAttributes(
			attribute.String(telemetrytags.Exceptions().Message, err.Error()),
			attribute.String(telemetrytags.Exceptions().Stacktrace, stackTraceError),
		)
		span.RecordError(err)
	}

	return err
}

func TraceErrStatusFromSpan(span trace.Span, err error) error {
	isError := err != nil

	span.SetStatus(codes.Error, err.Error())

	if isError {
		stackTraceError := errorUtils.ErrorsWithStack(err)

		// https://opentelemetry.io/docs/instrumentation/go/manual/#record-errors
		span.SetAttributes(
			attribute.String(telemetrytags.Exceptions().Message, err.Error()),
			attribute.String(telemetrytags.Exceptions().Stacktrace, stackTraceError),
		)
		span.RecordError(err)
	}

	return err
}

// HTTPTraceStatusFromSpanWithCode create an error span with specific status code if we have an error and a successful span when error is nil with a specific status.
func HTTPTraceStatusFromSpanWithCode(
	span trace.Span,
	err error,
	code int,
) error {
	if err != nil {
		stackTraceError := errorUtils.ErrorsWithStack(err)

		// https://opentelemetry.io/docs/instrumentation/go/manual/#record-errors
		span.SetAttributes(
			attribute.String(telemetrytags.Exceptions().Message, err.Error()),
			attribute.String(telemetrytags.Exceptions().Stacktrace, stackTraceError),
		)
		span.RecordError(err)
	}

	if code > 0 {
		// httpconv doesn't exist in semconv v1.21.0, and it moved to `opentelemetry-go-contrib` pkg
		// https://github.com/open-telemetry/opentelemetry-go/pull/4362
		// https://github.com/open-telemetry/opentelemetry-go/issues/4081
		// using ClientStatus instead of ServerStatus for consideration of 4xx status as error
		span.SetStatus(httpconv.ClientStatus(code))
		span.SetAttributes(semconv.HTTPStatusCode(code))
	} else {
		span.SetStatus(codes.Error, "")
		span.SetAttributes(semconv.HTTPStatusCode(http.StatusInternalServerError))
	}

	return err
}

// HTTPTraceStatusFromContext create an error span if we have an error and a successful span when error is nil.
func HTTPTraceStatusFromContext(ctx context.Context, err error) error {
	// https://opentelemetry.io/docs/instrumentation/go/manual/#record-errors
	span := trace.SpanFromContext(ctx)

	defer span.End()

	return HTTPTraceStatusFromSpan(span, err)
}

func TraceStatusFromContext(ctx context.Context, err error) error {
	// https://opentelemetry.io/docs/instrumentation/go/manual/#record-errors
	span := trace.SpanFromContext(ctx)

	defer span.End()

	return TraceStatusFromSpan(span, err)
}

func TraceErrStatusFromContext(ctx context.Context, err error) error {
	// https://opentelemetry.io/docs/instrumentation/go/manual/#record-errors
	span := trace.SpanFromContext(ctx)

	defer span.End()

	return TraceErrStatusFromSpan(span, err)
}

// GrpcTraceErrFromSpan setting span with status error with error message.
func GrpcTraceErrFromSpan(span trace.Span, err error) error {
	isError := err != nil

	span.SetStatus(codes.Error, err.Error())

	if isError {
		stackTraceError := errorUtils.ErrorsWithStack(err)
		// https://opentelemetry.io/docs/instrumentation/go/manual/#record-errors
		span.SetAttributes(
			attribute.String(telemetrytags.Exceptions().Message, err.Error()),
			attribute.String(telemetrytags.Exceptions().Stacktrace, stackTraceError),
		)

		if customErrors.IsCustomError(err) {
			grpcErr := grpcerrors.ParseError(err)
			span.SetAttributes(
				semconv.RPCGRPCStatusCodeKey.Int(int(grpcErr.GetStatus())),
			)
		}

		span.RecordError(err)
	}

	return err
}

// GrpcTraceErrFromSpanWithCode setting span with status error with error message.
func GrpcTraceErrFromSpanWithCode(span trace.Span, err error, code int) error {
	isError := err != nil

	span.SetStatus(codes.Error, err.Error())

	if isError {
		stackTraceError := errorUtils.ErrorsWithStack(err)
		// https://opentelemetry.io/docs/instrumentation/go/manual/#record-errors
		span.SetAttributes(
			attribute.String(telemetrytags.Exceptions().Message, err.Error()),
			attribute.String(telemetrytags.Exceptions().Stacktrace, stackTraceError),
		)
		span.SetAttributes(semconv.RPCGRPCStatusCodeKey.Int(code))
		span.RecordError(err)
	}

	return err
}

func GetParentSpanContext(span trace.Span) trace.SpanContext {
	readWriteSpan, ok := span.(trace2.ReadWriteSpan)
	if !ok {
		return trace.SpanContext{}
	}

	return readWriteSpan.Parent()
}

func ContextWithParentSpan(
	parent context.Context,
	span trace.Span,
) context.Context {
	return context.WithValue(parent, parentSpanKey, span)
}

func ParentSpanFromContext(ctx context.Context) trace.Span {
	_, nopSpan := noop.NewTracerProvider().Tracer("").Start(ctx, "")
	if ctx == nil {
		return nopSpan
	}

	if span, ok := ctx.Value(parentSpanKey).(trace.Span); ok {
		return span
	}

	return nopSpan
}

func CopyFromParentSpanAttribute(
	ctx context.Context,
	span trace.Span,
	attributeName string,
	parentAttributeName string,
) {
	parentAtt := GetParentSpanAttribute(ctx, parentAttributeName)
	if reflect.ValueOf(parentAtt).IsZero() {
		return
	}

	span.SetAttributes(
		attribute.String(attributeName, parentAtt.Value.AsString()),
	)
}

func CopyFromParentSpanAttributeIfNotSet(
	ctx context.Context,
	span trace.Span,
	attributeName string,
	attributeValue string,
	parentAttributeName string,
) {
	if attributeValue != "" {
		span.SetAttributes(attribute.String(attributeName, attributeValue))

		return
	}

	CopyFromParentSpanAttribute(ctx, span, attributeName, parentAttributeName)
}

func GetParentSpanAttribute(
	ctx context.Context,
	parentAttributeName string,
) attribute.KeyValue {
	parentSpan := ParentSpanFromContext(ctx)

	readWriteSpan, ok := parentSpan.(trace2.ReadWriteSpan)
	if !ok {
		return attribute.KeyValue{}
	}

	att := linq.From(readWriteSpan.Attributes()).
		FirstWithT(func(att attribute.KeyValue) bool { return string(att.Key) == parentAttributeName })

	return mustKeyValue(att)
}

// mustKeyValue panics when att is not an attribute.KeyValue, matching the previous unchecked assertion.
func mustKeyValue(att any) attribute.KeyValue {
	kv, ok := att.(attribute.KeyValue)
	if !ok {
		panic(fmt.Sprintf("span attribute is not attribute.KeyValue: %T", att))
	}

	return kv
}

func GetSpanAttributeFromCurrentContext(
	ctx context.Context,
	attributeName string,
) attribute.KeyValue {
	span := trace.SpanFromContext(ctx)

	readWriteSpan, ok := span.(trace2.ReadWriteSpan)
	if !ok {
		return attribute.KeyValue{}
	}

	att := linq.From(readWriteSpan.Attributes()).
		FirstWithT(func(att attribute.KeyValue) bool { return string(att.Key) == attributeName })

	return mustKeyValue(att)
}

func GetSpanAttribute(
	span trace.Span,
	attributeName string,
) attribute.KeyValue {
	readWriteSpan, ok := span.(trace2.ReadWriteSpan)
	if !ok {
		return attribute.KeyValue{}
	}

	att := linq.From(readWriteSpan.Attributes()).
		FirstWithT(func(att attribute.KeyValue) bool { return string(att.Key) == attributeName })

	return mustKeyValue(att)
}

func MapsToAttributes(maps map[string]interface{}) []attribute.KeyValue {
	var att []attribute.KeyValue

	for key, val := range maps {
		switch val := val.(type) {
		case string:
			att = append(att, attribute.String(key, val))
		case int64:
			att = append(att, attribute.Int64(key, val))
		case int:
			att = append(att, attribute.Int(key, val))
		case int32:
			att = append(att, attribute.Int64(key, int64(val)))
		case float64:
			att = append(att, attribute.Float64(key, val))
		case float32:
			att = append(att, attribute.Float64(key, float64(val)))
		case bool:
			att = append(att, attribute.Bool(key, val))
		}
	}

	return att
}

func MetadataToSet(meta metadata.Metadata) attribute.Set {
	var keyValue []attribute.KeyValue

	for key, val := range meta {
		if s, ok := val.(string); ok {
			keyValue = append(keyValue, attribute.String(key, s))
		}
	}

	return attribute.NewSet(keyValue...)
}
