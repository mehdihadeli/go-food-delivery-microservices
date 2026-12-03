package eventstroredb

import (
	"context"
	"fmt"
	"reflect"

	"emperror.dev/errors"
	"github.com/EventStore/EventStore-Client-Go/esdb"
	"github.com/ahmetb/go-linq/v3"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/domain"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/store"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
	appendResult "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/append_result"
	streamName "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_name"
	readPosition "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_position/read_position"
	expectedStreamVersion "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_version"
	esErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/attribute"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/otel/tracing/utils"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	uuid "github.com/satori/go.uuid"
	attribute2 "go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const (
	aggregateField          = "Aggregate"
	streamIDField           = "StreamId"
	appendEventsResultField = "AppendEventsResult"
)

type esdbAggregateStore[T models.IHaveEventSourcedAggregate] struct {
	log          logger.Logger
	eventStore   store.EventStore
	serializer   *EsdbSerializer
	tracer       trace.Tracer
	typeRegistry *typeMapper.TypeMapper
}

func NewEventStoreAggregateStore[T models.IHaveEventSourcedAggregate](
	log logger.Logger,
	eventStore store.EventStore,
	serializer *EsdbSerializer,
	tracer trace.Tracer,
	typeRegistry *typeMapper.TypeMapper,
) store.AggregateStore[T] {
	return &esdbAggregateStore[T]{
		log:          log,
		eventStore:   eventStore,
		serializer:   serializer,
		tracer:       tracer,
		typeRegistry: typeRegistry,
	}
}

func (a *esdbAggregateStore[T]) StoreWithVersion(
	ctx context.Context,
	aggregate T,
	eventMetadata metadata.Metadata,
	expectedVersion expectedStreamVersion.ExpectedStreamVersion,
) (*appendResult.AppendEventsResult, error) {
	ctx, span := a.tracer.Start(ctx, "esdbAggregateStore.StoreWithVersion")
	span.SetAttributes(
		attribute2.String("AggregateID", aggregate.ID().String()),
	)

	defer span.End()

	if len(aggregate.UncommittedEvents()) == 0 {
		a.log.Infow(
			fmt.Sprintf(
				"[esdbAggregateStore.StoreWithVersion] No events to store for aggregateId %s",
				aggregate.ID(),
			),
			logger.Fields{"AggregateID": aggregate.ID()},
		)

		return appendResult.NoOp(), nil
	}

	streamID := streamName.For[T](aggregate)
	span.SetAttributes(attribute2.String(streamIDField, streamID.String()))

	var streamEvents []*models.StreamEvent

	linq.From(aggregate.UncommittedEvents()).
		SelectIndexedT(func(i int, domainEvent domain.IDomainEvent) *models.StreamEvent {
			var inInterface map[string]interface{}

			err := a.serializer.eventSerializer.Serializer().
				DecodeWithMapStructure(domainEvent, &inInterface)
			if err != nil {
				return nil
			}

			return a.serializer.DomainEventToStreamEvent(
				domainEvent,
				eventMetadata,
				int64(i)+aggregate.OriginalVersion(),
			)
		}).
		ToSlice(&streamEvents)

	streamAppendResult, err := a.eventStore.AppendEvents(
		ctx,
		streamID,
		expectedVersion,
		streamEvents,
	)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(
			span,
			errors.WrapIff(
				err,
				"[esdbAggregateStore_StoreWithVersion:AppendEvents] error in storing aggregate with id {%d}",
				aggregate.ID(),
			),
		)
	}

	aggregate.MarkUncommittedEventAsCommitted()

	span.SetAttributes(attribute.Object(aggregateField, aggregate))

	a.log.Infow(
		fmt.Sprintf(
			"[esdbAggregateStore.StoreWithVersion] aggregate with id %d stored successfully",
			aggregate.ID(),
		),
		logger.Fields{aggregateField: aggregate, streamIDField: streamID},
	)

	return streamAppendResult, nil
}

func (a *esdbAggregateStore[T]) Store(
	ctx context.Context,
	aggregate T,
	eventMetadata metadata.Metadata,
) (*appendResult.AppendEventsResult, error) {
	ctx, span := a.tracer.Start(ctx, "esdbAggregateStore.Store")
	defer span.End()

	expectedVersion := expectedStreamVersion.FromInt64(
		aggregate.OriginalVersion(),
	)

	streamAppendResult, err := a.StoreWithVersion(
		ctx,
		aggregate,
		eventMetadata,
		expectedVersion,
	)
	if err != nil {
		return nil, utils.TraceErrStatusFromSpan(
			span,
			errors.WrapIff(
				err,
				"[esdbAggregateStore_Store:StoreWithVersion] failed to store aggregate with id{%v}",
				aggregate.ID(),
			),
		)
	}

	return streamAppendResult, nil
}

func (a *esdbAggregateStore[T]) Load(
	ctx context.Context,
	aggregateID uuid.UUID,
) (T, error) {
	ctx, span := a.tracer.Start(ctx, "esdbAggregateStore.Load")
	defer span.End()

	position := readPosition.Start

	return a.LoadWithReadPosition(ctx, aggregateID, position)
}

func (a *esdbAggregateStore[T]) LoadWithReadPosition(
	ctx context.Context,
	aggregateID uuid.UUID,
	position readPosition.StreamReadPosition,
) (T, error) {
	ctx, span := a.tracer.Start(ctx, "esdbAggregateStore.LoadWithReadPosition")
	span.SetAttributes(attribute2.String("AggregateID", aggregateID.String()))

	defer span.End()

	var typeNameType T

	aggregateInstance := a.typeRegistry.InstancePointerByTypeName(
		typeMapper.GetFullTypeName(typeNameType),
	)

	aggregate, ok := aggregateInstance.(T)
	if !ok {
		return *new(T), errors.Errorf(
			"[esdbAggregateStore_LoadWithReadPosition] aggregate is not a %s",
			typeMapper.GetFullTypeName(typeNameType),
		)
	}

	method := reflect.ValueOf(aggregate).MethodByName("NewEmptyAggregate")
	if !method.IsValid() {
		return *new(T), utils.TraceErrStatusFromSpan(
			span,
			errors.New(
				"[esdbAggregateStore_LoadWithReadPosition:MethodByName] aggregate does not have a `NewEmptyAggregate` method",
			),
		)
	}

	method.Call([]reflect.Value{})

	streamID := streamName.ForID[T](aggregateID)
	span.SetAttributes(attribute2.String(streamIDField, streamID.String()))

	streamEvents, err := a.getStreamEvents(ctx, streamID, position)
	if errors.Is(err, esdb.ErrStreamNotFound) || len(streamEvents) == 0 {
		return *new(T), utils.TraceErrStatusFromSpan(
			span,
			errors.WithMessage(
				esErrors.NewAggregateNotFoundError(err, aggregateID),
				"[esdbAggregateStore.LoadWithReadPosition] error in loading aggregate",
			),
		)
	}

	if err != nil {
		return *new(T), utils.TraceErrStatusFromSpan(
			span,
			errors.WrapIff(
				err,
				"[esdbAggregateStore.LoadWithReadPosition:MethodByName] error in loading aggregate {%s}",
				aggregateID.String(),
			),
		)
	}

	var meta metadata.Metadata

	var domainEvents []domain.IDomainEvent

	linq.From(streamEvents).
		Distinct().
		SelectT(func(streamEvent *models.StreamEvent) domain.IDomainEvent {
			meta = streamEvent.Metadata

			return streamEvent.Event
		}).
		ToSlice(&domainEvents)

	err = aggregate.LoadFromHistory(domainEvents, meta)
	if err != nil {
		return *new(T), utils.TraceStatusFromSpan(span, err)
	}

	a.log.Infow(
		fmt.Sprintf("Loaded aggregate with streamId {%s} and aggregateId {%s}",
			streamID.String(),
			aggregateID.String()),
		logger.Fields{aggregateField: aggregate, streamIDField: streamID.String()},
	)

	span.SetAttributes(attribute.Object(aggregateField, aggregate))

	return aggregate, nil
}

func (a *esdbAggregateStore[T]) Exists(
	ctx context.Context,
	aggregateID uuid.UUID,
) (bool, error) {
	ctx, span := a.tracer.Start(ctx, "esdbAggregateStore.Exists")
	span.SetAttributes(attribute2.String("AggregateID", aggregateID.String()))

	defer span.End()

	streamID := streamName.ForID[T](aggregateID)
	span.SetAttributes(attribute2.String(streamIDField, streamID.String()))

	return a.eventStore.StreamExists(ctx, streamID)
}

func (a *esdbAggregateStore[T]) getStreamEvents(
	ctx context.Context,
	streamID streamName.StreamName,
	position readPosition.StreamReadPosition,
) ([]*models.StreamEvent, error) {
	pageSize := 500

	var streamEvents []*models.StreamEvent

	for {
		events, err := a.eventStore.ReadEvents(
			ctx,
			streamID,
			position,
			uint64(pageSize),
		)
		if err != nil {
			return nil, errors.WrapIff(
				err,
				"[esdbAggregateStore_getStreamEvents:ReadEvents] failed to read events",
			)
		}

		streamEvents = append(streamEvents, events...)
		if len(events) < pageSize {
			break
		}

		position = readPosition.FromInt64(int64(len(events)) + position.Value())
	}

	return streamEvents, nil
}
