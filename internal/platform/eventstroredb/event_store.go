package eventstroredb

import (
	"context"
	"fmt"
	"math"

	"emperror.dev/errors"
	"github.com/EventStore/EventStore-Client-Go/esdb"
	"github.com/ahmetb/go-linq/v3"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/store"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
	appendResult "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/append_result"
	streamNameModel "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_name"
	readPositionModel "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_position/read_position"
	truncatePositionModel "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_position/truncatePosition"
	expectedStreamVersion "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_version"
	esErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/attribute"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	attribute2 "go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// https://developers.eventstore.com/clients/grpc/reading-events.html#reading-from-a-stream
// https://developers.eventstore.com/clients/grpc/appending-events.html#append-your-first-event
type eventStoreDbEventStore struct {
	log        logger.Logger
	client     *esdb.Client
	serializer *EsdbSerializer
	tracer     trace.Tracer
}

func NewEventStoreDbEventStore(
	log logger.Logger,
	client *esdb.Client,
	serializer *EsdbSerializer,
	tracer trace.Tracer,
) store.EventStore {
	return &eventStoreDbEventStore{
		log:        log,
		client:     client,
		serializer: serializer,
		tracer:     tracer,
	}
}

func (e *eventStoreDbEventStore) StreamExists(
	ctx context.Context,
	streamName streamNameModel.StreamName,
) (bool, error) {
	ctx, span := e.tracer.Start(ctx, "eventStoreDbEventStore.StreamExists")

	span.SetAttributes(attribute2.String("StreamName", streamName.String()))
	defer span.End()

	stream, err := e.client.ReadStream(
		ctx,
		streamName.String(),
		esdb.ReadStreamOptions{
			Direction: esdb.Backwards,
			From:      esdb.End{},
		},
		1)
	if err != nil {
		return false, utils.TraceErrStatusFromSpan(
			span,
			errors.WithMessage(
				esErrors.NewReadStreamError(err),
				"error in reading stream",
			),
		)
	}

	defer stream.Close()

	return stream != nil, nil
}

func (e *eventStoreDbEventStore) AppendEvents(
	ctx context.Context,
	streamName streamNameModel.StreamName,
	expectedVersion expectedStreamVersion.ExpectedStreamVersion,
	events []*models.StreamEvent,
) (*appendResult.AppendEventsResult, error) {
	ctx, span := e.tracer.Start(ctx, "eventStoreDbEventStore.AppendEvents")

	span.SetAttributes(attribute2.String("StreamName", streamName.String()))
	defer span.End()

	var eventsData []esdb.EventData
	linq.From(events).SelectT(func(s *models.StreamEvent) esdb.EventData {
		data, err := e.serializer.StreamEventToEventData(s)
		if err != nil {
			return esdb.EventData{}
		}

		return data
	}).ToSlice(&eventsData)

	var appendEventsResult *appendResult.AppendEventsResult

	expectedRevision, err := e.serializer.ExpectedStreamVersionToEsdbExpectedRevision(
		expectedVersion,
	)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(span, err)
	}

	res, err := e.client.AppendToStream(
		ctx,
		streamName.String(),
		esdb.AppendToStreamOptions{
			ExpectedRevision: expectedRevision,
		},
		eventsData...)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(
			span,
			errors.WithMessage(
				esErrors.NewAppendToStreamError(err, streamName.String()),
				"error in appending to stream",
			),
		)
	}

	appendEventsResult = e.serializer.EsdbWriteResultToAppendEventResult(res)

	span.SetAttributes(
		attribute.Object(appendEventsResultField, appendEventsResult),
	)

	e.log.Infow(
		"events append to stream successfully",
		logger.Fields{
			appendEventsResultField: appendEventsResult,
			streamIDField:           streamName.String(),
		},
	)

	return appendEventsResult, nil
}

func (e *eventStoreDbEventStore) AppendNewEvents(
	ctx context.Context,
	streamName streamNameModel.StreamName,
	events []*models.StreamEvent,
) (*appendResult.AppendEventsResult, error) {
	ctx, span := e.tracer.Start(ctx, "eventStoreDbEventStore.AppendNewEvents")

	span.SetAttributes(attribute2.String("StreamName", streamName.String()))
	defer span.End()

	appendEventsResult, err := e.AppendEvents(
		ctx,
		streamName,
		expectedStreamVersion.NoStream,
		events,
	)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(
			span,
			errors.WithMessage(
				esErrors.NewAppendToStreamError(err, streamName.String()),
				"error in appending to stream",
			),
		)
	}

	span.SetAttributes(attribute.Object("AppendNewEvents", appendEventsResult))

	e.log.Infow(
		"events append to stream successfully",
		logger.Fields{
			appendEventsResultField: appendEventsResult,
			streamIDField:           streamName.String(),
		},
	)

	return appendEventsResult, nil
}

func (e *eventStoreDbEventStore) ReadEvents(
	ctx context.Context,
	streamName streamNameModel.StreamName,
	readPosition readPositionModel.StreamReadPosition,
	count uint64,
) ([]*models.StreamEvent, error) {
	ctx, span := e.tracer.Start(ctx, "eventStoreDbEventStore.ReadEvents")
	span.SetAttributes(attribute2.String("StreamName", streamName.String()))

	defer span.End()

	return e.readStreamEvents(ctx, span, streamName, esdb.Forwards, readPosition, count)
}

func (e *eventStoreDbEventStore) readStreamEvents(
	ctx context.Context,
	span trace.Span,
	streamName streamNameModel.StreamName,
	direction esdb.Direction,
	readPosition readPositionModel.StreamReadPosition,
	count uint64,
) ([]*models.StreamEvent, error) {
	readStream, err := e.client.ReadStream(
		ctx,
		streamName.String(),
		esdb.ReadStreamOptions{
			Direction: direction,
			From: e.serializer.StreamReadPositionToStreamPosition(
				readPosition,
			),
			ResolveLinkTos: true,
		},
		count)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(
			span,
			errors.WithMessage(
				esErrors.NewReadStreamError(err),
				"error in reading stream",
			),
		)
	}

	defer readStream.Close()

	resolvedEvents, err := e.serializer.EsdbReadStreamToResolvedEvents(
		readStream,
	)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"error in converting to resolved events",
			),
		)
	}

	events, err := e.serializer.ResolvedEventsToStreamEvents(resolvedEvents)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(
			span,
			errors.WrapIf(
				err,
				"error in converting to stream events",
			),
		)
	}

	return events, nil
}

func (e *eventStoreDbEventStore) ReadEventsWithMaxCount(
	ctx context.Context,
	streamName streamNameModel.StreamName,
	readPosition readPositionModel.StreamReadPosition,
) ([]*models.StreamEvent, error) {
	ctx, span := e.tracer.Start(
		ctx,
		"eventStoreDbEventStore.ReadEventsWithMaxCount",
	)

	span.SetAttributes(attribute2.String("StreamName", streamName.String()))
	defer span.End()

	return e.ReadEvents(ctx, streamName, readPosition, uint64(math.MaxUint64))
}

func (e *eventStoreDbEventStore) ReadEventsFromStart(
	ctx context.Context,
	streamName streamNameModel.StreamName,
	count uint64,
) ([]*models.StreamEvent, error) {
	ctx, span := e.tracer.Start(
		ctx,
		"eventStoreDbEventStore.ReadEventsFromStart",
	)

	span.SetAttributes(attribute2.String("StreamName", streamName.String()))
	defer span.End()

	return e.ReadEvents(ctx, streamName, readPositionModel.Start, count)
}

func (e *eventStoreDbEventStore) ReadEventsBackwards(
	ctx context.Context,
	streamName streamNameModel.StreamName,
	readPosition readPositionModel.StreamReadPosition,
	count uint64,
) ([]*models.StreamEvent, error) {
	ctx, span := e.tracer.Start(
		ctx,
		"eventStoreDbEventStore.ReadEventsBackwards",
	)

	span.SetAttributes(attribute2.String("StreamName", streamName.String()))
	defer span.End()

	return e.readStreamEvents(ctx, span, streamName, esdb.Backwards, readPosition, count)
}

func (e *eventStoreDbEventStore) ReadEventsBackwardsWithMaxCount(
	ctx context.Context,
	streamName streamNameModel.StreamName,
	readPosition readPositionModel.StreamReadPosition,
) ([]*models.StreamEvent, error) {
	ctx, span := e.tracer.Start(
		ctx,
		"eventStoreDbEventStore.ReadEventsBackwardsWithMaxCount",
	)
	span.SetAttributes(attribute2.String("StreamName", streamName.String()))

	defer span.End()

	return e.ReadEventsBackwards(
		ctx,
		streamName,
		readPosition,
		uint64(math.MaxUint64),
	)
}

func (e *eventStoreDbEventStore) ReadEventsBackwardsFromEnd(
	ctx context.Context,
	streamName streamNameModel.StreamName,
	count uint64,
) ([]*models.StreamEvent, error) {
	ctx, span := e.tracer.Start(
		ctx,
		"eventStoreDbEventStore.ReadEventsBackwardsWithMaxCount",
	)
	span.SetAttributes(attribute2.String("StreamName", streamName.String()))

	defer span.End()

	return e.ReadEventsBackwards(ctx, streamName, readPositionModel.End, count)
}

func (e *eventStoreDbEventStore) TruncateStream(
	ctx context.Context,
	streamName streamNameModel.StreamName,
	truncatePosition truncatePositionModel.StreamTruncatePosition,
	expectedVersion expectedStreamVersion.ExpectedStreamVersion,
) (*appendResult.AppendEventsResult, error) {
	ctx, span := e.tracer.Start(ctx, "eventStoreDbEventStore.TruncateStream")

	span.SetAttributes(attribute2.String("StreamName", streamName.String()))
	defer span.End()

	truncateBefore, err := e.serializer.StreamTruncatePositionToInt64(truncatePosition)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(span, err)
	}

	expectedRevision, err := e.serializer.ExpectedStreamVersionToEsdbExpectedRevision(
		expectedVersion,
	)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(span, err)
	}

	streamMetadata := esdb.StreamMetadata{}
	streamMetadata.SetTruncateBefore(truncateBefore)

	writeResult, err := e.client.SetStreamMetadata(
		ctx,
		streamName.String(),
		esdb.AppendToStreamOptions{
			ExpectedRevision: expectedRevision,
		},
		streamMetadata)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(
			span,
			errors.WithMessage(
				esErrors.NewTruncateStreamError(err, streamName.String()),
				"error in truncating stream",
			),
		)
	}

	span.SetAttributes(attribute.Object("WriteResult", writeResult))

	e.log.Infow(
		fmt.Sprintf(
			"stream with id %s truncated successfully",
			streamName.String(),
		),
		logger.Fields{
			"WriteResult": writeResult,
			streamIDField: streamName.String(),
		},
	)

	return e.serializer.EsdbWriteResultToAppendEventResult(writeResult), nil
}

func (e *eventStoreDbEventStore) DeleteStream(
	ctx context.Context,
	streamName streamNameModel.StreamName,
	expectedVersion expectedStreamVersion.ExpectedStreamVersion,
) error {
	ctx, span := e.tracer.Start(ctx, "eventStoreDbEventStore.DeleteStream")

	span.SetAttributes(attribute2.String("StreamName", streamName.String()))
	defer span.End()

	expectedRevision, err := e.serializer.ExpectedStreamVersionToEsdbExpectedRevision(
		expectedVersion,
	)
	if err != nil {
		return utils.TraceErrStatusFromSpan(span, err)
	}

	deleteResult, err := e.client.DeleteStream(
		ctx,
		streamName.String(),
		esdb.DeleteStreamOptions{
			ExpectedRevision: expectedRevision,
		})
	if err != nil {
		return utils.TraceErrStatusFromSpan(
			span,
			errors.WithMessage(
				esErrors.NewDeleteStreamError(err, streamName.String()),
				"error in deleting stream",
			),
		)
	}

	span.SetAttributes(attribute.Object("DeleteResult", deleteResult))

	e.log.Infow(
		fmt.Sprintf(
			"stream with id %s deleted successfully",
			streamName.String(),
		),
		logger.Fields{
			"DeleteResult": deleteResult,
			streamIDField:  streamName.String(),
		},
	)

	return nil
}
