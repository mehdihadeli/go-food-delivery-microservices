package persistmessage

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	uuid "github.com/satori/go.uuid"
)

type MessagePersistenceService interface {
	Add(ctx context.Context, storeMessage *StoreMessage) error
	Update(ctx context.Context, storeMessage *StoreMessage) error
	ChangeState(
		ctx context.Context,
		messageID uuid.UUID,
		status MessageStatus,
	) error
	GetAllActive(ctx context.Context) ([]*StoreMessage, error)
	GetByFilter(
		ctx context.Context,
		predicate func(*StoreMessage) bool,
	) ([]*StoreMessage, error)
	GetByID(ctx context.Context, id uuid.UUID) (*StoreMessage, error)
	Remove(ctx context.Context, storeMessage *StoreMessage) (bool, error)
	CleanupMessages(ctx context.Context) error
	Process(ctx context.Context, messageID string) error
	ProcessAll(ctx context.Context) error
	AddPublishMessage(
		ctx context.Context,
		messageEnvelope types.MessageEnvelope,
	) error
	AddReceivedMessage(
		ctx context.Context,
		messageEnvelope types.MessageEnvelope,
	) error
	// AddInternalMessage(
	//	internalCommand InternalMessage,
	//	ctx context.Context,
	// ) error
}
