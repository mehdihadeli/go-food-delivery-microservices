package messagepersistence

import (
	"context"
	"errors"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/persistmessage"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/serializer"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	uuid "github.com/satori/go.uuid"
)

var errMessageEnvelopeMessageNil = errors.New("messageEnvelope.Message is nil")

type postgresMessagePersistenceService struct {
	messagingDBContext *PostgresMessagePersistenceDBContext
	messageSerializer  serializer.MessageSerializer
	logger             logger.Logger
}

func (m *postgresMessagePersistenceService) Process(_ context.Context, _ string) error {
	// Not implemented yet: always panics.
	panic("implement me")
}

func (m *postgresMessagePersistenceService) ProcessAll(_ context.Context) error {
	// Not implemented yet: always panics.
	panic("implement me")
}

func (m *postgresMessagePersistenceService) AddPublishMessage(
	_ context.Context,
	_ types.MessageEnvelope,
) error {
	// Not implemented yet: always panics.
	panic("implement me")
}

func (m *postgresMessagePersistenceService) AddReceivedMessage(
	_ context.Context,
	_ types.MessageEnvelope,
) error {
	// Not implemented yet: always panics.
	panic("implement me")
}

func (m *postgresMessagePersistenceService) AddMessageCore(
	ctx context.Context,
	messageEnvelope types.MessageEnvelope,
	deliveryType persistmessage.MessageDeliveryType,
) error {
	if messageEnvelope.Message == nil {
		return errMessageEnvelopeMessageNil
	}

	var id string

	switch message := messageEnvelope.Message.(type) {
	case types.IMessage:
		id = message.GeMessageID()
	// case IInternalCommand:
	//	id = message.InternalCommandId
	default:
		id = uuid.NewV4().String()
	}

	data, err := m.messageSerializer.SerializeEnvelop(messageEnvelope)
	if err != nil {
		return err
	}

	uuidID, err := uuid.FromString(id)
	if err != nil {
		return err
	}

	storeMessage := persistmessage.NewStoreMessage(
		uuidID,
		messageEnvelope.Message.GetMessageFullTypeName(),
		string(data.Data),
		deliveryType,
	)

	err = m.Add(ctx, storeMessage)
	if err != nil {
		return err
	}

	m.logger.Infof(
		"Message with id: %v and delivery type: %v saved in persistence message store",
		id,
		deliveryType,
	)

	return nil
}

func NewPostgresMessageService(
	postgresMessagePersistenceDBContext *PostgresMessagePersistenceDBContext,
	l logger.Logger,
) persistmessage.MessagePersistenceService {
	return &postgresMessagePersistenceService{
		messagingDBContext: postgresMessagePersistenceDBContext,
		logger:             l,
	}
}

func (m *postgresMessagePersistenceService) Add(
	ctx context.Context,
	storeMessage *persistmessage.StoreMessage,
) error {
	dbContext := m.messagingDBContext.WithTxIfExists(ctx)

	// https://gorm.io/docs/create.html
	result := dbContext.DB().Create(storeMessage)
	if result.Error != nil {
		return customErrors.NewConflictErrorWrap(
			result.Error,
			"storeMessage already exists",
		)
	}

	m.logger.Infof("Number of affected rows are: %d", result.RowsAffected)

	return nil
}

func (m *postgresMessagePersistenceService) Update(
	ctx context.Context,
	storeMessage *persistmessage.StoreMessage,
) error {
	dbContext := m.messagingDBContext.WithTxIfExists(ctx)

	// https://gorm.io/docs/update.html
	result := dbContext.DB().Updates(storeMessage)
	if result.Error != nil {
		return customErrors.NewInternalServerErrorWrap(
			result.Error,
			"error in updating the storeMessage",
		)
	}

	m.logger.Infof("Number of affected rows are: %d", result.RowsAffected)

	return nil
}

func (m *postgresMessagePersistenceService) ChangeState(
	ctx context.Context,
	messageID uuid.UUID,
	status persistmessage.MessageStatus,
) error {
	storeMessage, err := m.GetByID(ctx, messageID)
	if err != nil {
		return customErrors.NewNotFoundErrorWrap(
			err,
			fmt.Sprintf(
				"storeMessage with id %#q not found in the database",
				messageID.String(),
			),
		)
	}

	storeMessage.MessageStatus = status
	err = m.Update(ctx, storeMessage)

	return err
}

func (m *postgresMessagePersistenceService) GetAllActive(
	ctx context.Context,
) ([]*persistmessage.StoreMessage, error) {
	var storeMessages []*persistmessage.StoreMessage

	predicate := func(sm *persistmessage.StoreMessage) bool {
		return sm.MessageStatus == persistmessage.Stored
	}

	dbContext := m.messagingDBContext.WithTxIfExists(ctx)

	result := dbContext.DB().Where(predicate).Find(&storeMessages)
	if result.Error != nil {
		return nil, result.Error
	}

	return storeMessages, nil
}

func (m *postgresMessagePersistenceService) GetByFilter(
	ctx context.Context,
	predicate func(*persistmessage.StoreMessage) bool,
) ([]*persistmessage.StoreMessage, error) {
	var storeMessages []*persistmessage.StoreMessage

	dbContext := m.messagingDBContext.WithTxIfExists(ctx)
	result := dbContext.DB().Where(predicate).Find(&storeMessages)

	if result.Error != nil {
		return nil, result.Error
	}

	return storeMessages, nil
}

func (m *postgresMessagePersistenceService) GetByID(
	_ context.Context,
	id uuid.UUID,
) (*persistmessage.StoreMessage, error) {
	var storeMessage *persistmessage.StoreMessage

	// https://gorm.io/docs/query.html#Retrieving-objects-with-primary-key
	// https://gorm.io/docs/query.html#Struct-amp-Map-Conditions
	// https://gorm.io/docs/query.html#Inline-Condition
	// https://gorm.io/docs/advanced_query.html
	result := m.messagingDBContext.DB().Find(&storeMessage, id)
	if result.Error != nil {
		return nil, customErrors.NewNotFoundErrorWrap(
			result.Error,
			fmt.Sprintf(
				"storeMessage with id %#q not found in the database",
				id.String(),
			),
		)
	}

	m.logger.Infof("Number of affected rows are: %d", result.RowsAffected)

	return storeMessage, nil
}

func (m *postgresMessagePersistenceService) Remove(
	ctx context.Context,
	storeMessage *persistmessage.StoreMessage,
) (bool, error) {
	id := storeMessage.ID

	storeMessage, err := m.GetByID(ctx, id)
	if err != nil {
		return false, customErrors.NewNotFoundErrorWrap(
			err,
			fmt.Sprintf(
				"storeMessage with id %#q not found in the database",
				id.String(),
			),
		)
	}

	dbContext := m.messagingDBContext.WithTxIfExists(ctx)

	result := dbContext.DB().Delete(storeMessage, id)
	if result.Error != nil {
		return false, customErrors.NewInternalServerErrorWrap(
			result.Error,
			fmt.Sprintf(
				"error in deleting storeMessage with id %#q in the database",
				id.String(),
			),
		)
	}

	m.logger.Infof("Number of affected rows are: %d", result.RowsAffected)

	return true, nil
}

func (m *postgresMessagePersistenceService) CleanupMessages(
	ctx context.Context,
) error {
	predicate := func(sm *persistmessage.StoreMessage) bool {
		return sm.MessageStatus == persistmessage.Processed
	}

	dbContext := m.messagingDBContext.WithTxIfExists(ctx)

	result := dbContext.DB().
		Where(predicate).
		Delete(&persistmessage.StoreMessage{})

	if result.Error != nil {
		return result.Error
	}

	m.logger.Infof("Number of affected rows are: %d", result.RowsAffected)

	return nil
}
