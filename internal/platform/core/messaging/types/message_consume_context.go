package types

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
)

type MessageConsumeContext interface {
	MessageID() string
	CorrelationID() string
	MessageType() string
	Created() time.Time
	ContentType() string
	DeliveryTag() uint64
	Metadata() metadata.Metadata
	Message() IMessage
}

type messageConsumeContext struct {
	metadata      metadata.Metadata
	contentType   string
	messageType   string
	messageID     string
	created       time.Time
	tag           uint64
	correlationID string
	message       IMessage
}

func NewMessageConsumeContext(
	message IMessage,
	meta metadata.Metadata,
	contentType string,
	messageType string,
	created time.Time,
	deliveryTag uint64,
	messageID string,
	correlationID string,
) MessageConsumeContext {
	return &messageConsumeContext{
		message:       message,
		metadata:      meta,
		contentType:   contentType,
		messageID:     messageID,
		tag:           deliveryTag,
		created:       created,
		messageType:   messageType,
		correlationID: correlationID,
	}
}

func (m *messageConsumeContext) Message() IMessage {
	return m.message
}

func (m *messageConsumeContext) MessageID() string {
	return m.messageID
}

func (m *messageConsumeContext) CorrelationID() string {
	return m.correlationID
}

func (m *messageConsumeContext) MessageType() string {
	return m.messageType
}

func (m *messageConsumeContext) ContentType() string {
	return m.contentType
}

func (m *messageConsumeContext) Metadata() metadata.Metadata {
	return m.metadata
}

func (m *messageConsumeContext) Created() time.Time {
	return m.created
}

func (m *messageConsumeContext) DeliveryTag() uint64 {
	return m.tag
}
