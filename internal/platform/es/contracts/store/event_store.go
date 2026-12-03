package store

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
	appendResult "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/append_result"
	streamName "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_name"
	readPosition "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_position/read_position"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_position/truncatePosition"
	expectedStreamVersion "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_version"
)

type EventStore interface {
	// StreamExists Check if specific stream exists in the store
	StreamExists(ctx context.Context, streamName streamName.StreamName) (bool, error)

	// ReadEventsFromStart Read events for existing stream and start position with specified events count.
	ReadEventsFromStart(
		ctx context.Context,
		streamName streamName.StreamName,
		count uint64,
	) ([]*models.StreamEvent, error)

	// ReadEvents Read events for a specific stream and position in forward mode with specified events count.
	ReadEvents(
		ctx context.Context,
		streamName streamName.StreamName,
		readPosition readPosition.StreamReadPosition,
		count uint64,
	) ([]*models.StreamEvent, error)

	// ReadEventsWithMaxCount Read events for a specific stream and position in forward mode with max count.
	ReadEventsWithMaxCount(
		ctx context.Context,
		streamName streamName.StreamName,
		readPosition readPosition.StreamReadPosition,
	) ([]*models.StreamEvent, error)

	// ReadEventsBackwards Read events for a specific stream and position in backwards mode with specified events count.
	ReadEventsBackwards(
		ctx context.Context,
		streamName streamName.StreamName,
		readPosition readPosition.StreamReadPosition,
		count uint64,
	) ([]*models.StreamEvent, error)

	// ReadEventsBackwardsFromEnd Read events for a specific stream and end position in backwards mode with specified events count.
	ReadEventsBackwardsFromEnd(
		ctx context.Context,
		streamName streamName.StreamName,
		count uint64,
	) ([]*models.StreamEvent, error)

	// ReadEventsBackwardsWithMaxCount Read events for a specific stream and position in backwards mode with max events count.
	ReadEventsBackwardsWithMaxCount(
		ctx context.Context,
		stream streamName.StreamName,
		readPosition readPosition.StreamReadPosition,
	) ([]*models.StreamEvent, error)

	// AppendEvents Append events to aggregate with an existing or none existing stream.
	AppendEvents(
		ctx context.Context,
		streamName streamName.StreamName,
		expectedVersion expectedStreamVersion.ExpectedStreamVersion,
		events []*models.StreamEvent,
	) (*appendResult.AppendEventsResult, error)

	// AppendNewEvents Append events to aggregate with none existing stream.
	AppendNewEvents(
		ctx context.Context,
		streamName streamName.StreamName,
		events []*models.StreamEvent,
	) (*appendResult.AppendEventsResult, error)

	// TruncateStream Truncate a stream at a given position
	TruncateStream(
		ctx context.Context,
		streamName streamName.StreamName,
		truncatePosition truncatePosition.StreamTruncatePosition,
		expectedVersion expectedStreamVersion.ExpectedStreamVersion,
	) (*appendResult.AppendEventsResult, error)

	// DeleteStream Delete a stream
	DeleteStream(
		ctx context.Context,
		streamName streamName.StreamName,
		expectedVersion expectedStreamVersion.ExpectedStreamVersion,
	) error
}
