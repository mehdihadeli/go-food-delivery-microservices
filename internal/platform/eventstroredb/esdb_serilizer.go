package eventstroredb

import (
	"io"
	"math"
	"strings"

	"emperror.dev/errors"
	"github.com/EventStore/EventStore-Client-Go/esdb"
	"github.com/ahmetb/go-linq/v3"
	"github.com/gofrs/uuid"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/domain"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/serializer"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
	appendResult "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/append_result"
	readPosition "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_position/read_position"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_position/truncatePosition"
	expectedStreamVersion "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_version"
	esErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb/errors"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
	uuid2 "github.com/satori/go.uuid"
)

type EsdbSerializer struct {
	metadataSerializer serializer.MetadataSerializer
	eventSerializer    serializer.EventSerializer
}

func NewEsdbSerializer(
	metadataSerializer serializer.MetadataSerializer,
	eventSerializer serializer.EventSerializer,
) *EsdbSerializer {
	return &EsdbSerializer{
		metadataSerializer: metadataSerializer,
		eventSerializer:    eventSerializer,
	}
}

func (e *EsdbSerializer) StreamEventToEventData(
	streamEvent *models.StreamEvent,
) (esdb.EventData, error) {
	eventSerializationResult, err := e.eventSerializer.Serialize(streamEvent.Event)
	if err != nil {
		return esdb.EventData{}, err
	}

	metadataSerializationResult, err := e.metadataSerializer.Serialize(streamEvent.Metadata)
	if err != nil {
		return esdb.EventData{}, err
	}

	var contentType esdb.ContentType

	switch eventSerializationResult.ContentType {
	case "application/json":
		contentType = esdb.JsonContentType
	default:
		contentType = esdb.BinaryContentType
	}

	id, err := uuid.FromString(streamEvent.EventID.String())
	if err != nil {
		return esdb.EventData{}, err
	}

	return esdb.EventData{
		EventID:     id,
		EventType:   typeMapper.GetTypeName(streamEvent.Event),
		Data:        eventSerializationResult.Data,
		Metadata:    metadataSerializationResult,
		ContentType: contentType,
	}, nil
}

// int64ToUint64 returns an error instead of silently wrapping negative values.
func int64ToUint64(value int64) (uint64, error) {
	if value < 0 {
		return 0, errors.New("value overflows uint64: negative value")
	}

	return uint64(value), nil
}

// uint64ToInt64 returns an error instead of silently wrapping values above MaxInt64.
func uint64ToInt64(value uint64) (int64, error) {
	if value > math.MaxInt64 {
		return 0, errors.New("value overflows int64")
	}

	return int64(value), nil
}

func (e *EsdbSerializer) ExpectedStreamVersionToEsdbExpectedRevision(
	expectedVersion expectedStreamVersion.ExpectedStreamVersion,
) (esdb.ExpectedRevision, error) {
	if expectedVersion.IsNoStream() {
		return esdb.NoStream{}, nil
	}

	if expectedVersion.IsAny() {
		return esdb.Any{}, nil
	}

	if expectedVersion.IsStreamExists() {
		return esdb.StreamExists{}, nil
	}

	value, err := int64ToUint64(expectedVersion.Value())
	if err != nil {
		return nil, err
	}

	return esdb.StreamRevision{Value: value}, nil
}

func (e *EsdbSerializer) StreamReadPositionToStreamPosition(
	position readPosition.StreamReadPosition,
) esdb.StreamPosition {
	if position.IsEnd() {
		return esdb.End{}
	}

	if position.IsStart() {
		return esdb.Start{}
	}

	return esdb.Revision(1)
}

func (e *EsdbSerializer) StreamTruncatePositionToInt64(
	position truncatePosition.StreamTruncatePosition,
) (uint64, error) {
	return int64ToUint64(position.Value())
}

func (e *EsdbSerializer) EsdbReadStreamToResolvedEvents(
	stream *esdb.ReadStream,
) ([]*esdb.ResolvedEvent, error) {
	var events []*esdb.ResolvedEvent

	for {
		event, err := stream.Recv()
		if errors.Is(err, esdb.ErrStreamNotFound) {
			return nil, esErrors.NewStreamNotFoundError(err, event.Event.StreamID)
		}

		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			return nil, esErrors.NewReadStreamError(err)
		}

		events = append(events, event)
	}

	return events, nil
}

func (e *EsdbSerializer) EsdbPositionToStreamReadPosition(
	position esdb.Position,
) (readPosition.StreamReadPosition, error) {
	commit, err := uint64ToInt64(position.Commit)
	if err != nil {
		return 0, err
	}

	return readPosition.FromInt64(commit), nil
}

func (e *EsdbSerializer) ResolvedEventToStreamEvent(
	resolveEvent *esdb.ResolvedEvent,
) (*models.StreamEvent, error) {
	deserializedEvent, err := e.eventSerializer.Deserialize(
		resolveEvent.Event.Data,
		resolveEvent.Event.EventType,
		resolveEvent.Event.ContentType,
	)
	if err != nil {
		return nil, err
	}

	deserializedMeta, err := e.metadataSerializer.Deserialize(resolveEvent.Event.UserMetadata)
	if err != nil {
		return nil, err
	}

	id, err := uuid2.FromString(resolveEvent.Event.EventID.String())
	if err != nil {
		return nil, err
	}

	version, err := uint64ToInt64(resolveEvent.Event.EventNumber)
	if err != nil {
		return nil, err
	}

	position, err := e.EsdbPositionToStreamReadPosition(resolveEvent.OriginalEvent().Position)
	if err != nil {
		return nil, err
	}

	return &models.StreamEvent{
		EventID:  id,
		Event:    deserializedEvent,
		Metadata: deserializedMeta,
		Version:  version,
		Position: position.Value(),
	}, nil
}

func (e *EsdbSerializer) ResolvedEventsToStreamEvents(
	resolveEvents []*esdb.ResolvedEvent,
) ([]*models.StreamEvent, error) {
	var streamEvents []*models.StreamEvent

	linq.From(resolveEvents).WhereT(func(item *esdb.ResolvedEvent) bool {
		return !strings.HasPrefix(item.Event.EventType, "$")
	}).SelectT(func(item *esdb.ResolvedEvent) *models.StreamEvent {
		event, err := e.ResolvedEventToStreamEvent(item)
		if err != nil {
			return nil
		}

		return event
	}).ToSlice(&streamEvents)

	return streamEvents, nil
}

func (e *EsdbSerializer) EsdbWriteResultToAppendEventResult(
	writeResult *esdb.WriteResult,
) *appendResult.AppendEventsResult {
	return appendResult.From(writeResult.CommitPosition, writeResult.NextExpectedVersion)
}

func (e *EsdbSerializer) Serialize(
	data domain.IDomainEvent,
	meta metadata.Metadata,
) (*esdb.EventData, error) {
	serializedData, err := e.eventSerializer.Serialize(data)
	if err != nil {
		return nil, err
	}

	serializedMeta, err := e.metadataSerializer.Serialize(meta)
	if err != nil {
		return nil, err
	}

	id, err := uuid.NewV4()
	if err != nil {
		return nil, err
	}

	return &esdb.EventData{
		EventID:     id,
		EventType:   typeMapper.GetTypeName(data),
		Data:        serializedData.Data,
		ContentType: esdb.JsonContentType,
		Metadata:    serializedMeta,
	}, nil
}

func (e *EsdbSerializer) SerializeObject(
	data interface{},
	meta metadata.Metadata,
) (*esdb.EventData, error) {
	serializedData, err := e.eventSerializer.SerializeObject(data)
	if err != nil {
		return nil, err
	}

	serializedMeta, err := e.metadataSerializer.Serialize(meta)
	if err != nil {
		return nil, err
	}

	id, err := uuid.NewV4()
	if err != nil {
		return nil, err
	}

	return &esdb.EventData{
		EventID:     id,
		EventType:   typeMapper.GetTypeName(data),
		Data:        serializedData.Data,
		ContentType: esdb.JsonContentType,
		Metadata:    serializedMeta,
	}, nil
}

func (e *EsdbSerializer) Deserialize(
	resolveEvent *esdb.ResolvedEvent,
) (domain.IDomainEvent, metadata.Metadata, error) {
	eventType := resolveEvent.Event.EventType
	data := resolveEvent.Event.Data
	userMeta := resolveEvent.Event.UserMetadata

	payload, err := e.eventSerializer.Deserialize(
		data,
		eventType,
		resolveEvent.Event.ContentType,
	)
	if err != nil {
		return nil, nil, err
	}

	meta, err := e.metadataSerializer.Deserialize(userMeta)
	if err != nil {
		return nil, nil, err
	}

	return payload, meta, nil
}

func (e *EsdbSerializer) DeserializeObject(
	resolveEvent *esdb.ResolvedEvent,
) (interface{}, metadata.Metadata, error) {
	eventType := resolveEvent.Event.EventType
	data := resolveEvent.Event.Data
	userMeta := resolveEvent.Event.UserMetadata

	payload, err := e.eventSerializer.Deserialize(
		data,
		eventType,
		resolveEvent.Event.ContentType,
	)
	if err != nil {
		return nil, nil, err
	}

	meta, err := e.metadataSerializer.Deserialize(userMeta)
	if err != nil {
		return nil, nil, err
	}

	return payload, meta, nil
}

func (e *EsdbSerializer) DomainEventToStreamEvent(
	domainEvent domain.IDomainEvent,
	meta metadata.Metadata,
	position int64,
) *models.StreamEvent {
	return &models.StreamEvent{
		EventID:  uuid2.NewV4(),
		Event:    domainEvent,
		Metadata: meta,
		Version:  position,
		Position: position,
	}
}
