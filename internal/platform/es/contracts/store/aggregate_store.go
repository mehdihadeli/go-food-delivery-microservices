package store

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models"
	appendResult "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/append_result"
	readPosition "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_position/read_position"
	expectedStreamVersion "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_version"
	uuid "github.com/satori/go.uuid"
)

// AggregateStore is responsible for loading and saving Aggregate.
type AggregateStore[T models.IHaveEventSourcedAggregate] interface {
	// StoreWithVersion store the new or update aggregate state with expected version
	StoreWithVersion(
		ctx context.Context,
		aggregate T,
		metadata metadata.Metadata,
		expectedVersion expectedStreamVersion.ExpectedStreamVersion,
	) (*appendResult.AppendEventsResult, error)

	// Store the new or update aggregate state
	Store(ctx context.Context, aggregate T, metadata metadata.Metadata) (*appendResult.AppendEventsResult, error)

	// Load loads the most recent version of an aggregate to provided  into params aggregate with an id and start read position.
	Load(ctx context.Context, aggregateID uuid.UUID) (T, error)

	// LoadWithReadPosition loads the most recent version of an aggregate to provided  into params aggregate with an id and read position.
	LoadWithReadPosition(
		ctx context.Context,
		aggregateID uuid.UUID,
		position readPosition.StreamReadPosition,
	) (T, error)

	// Exists check aggregate exists by AggregateId.
	Exists(ctx context.Context, aggregateID uuid.UUID) (bool, error)
}
