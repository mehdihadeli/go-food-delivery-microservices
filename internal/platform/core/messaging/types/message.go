package types

import (
	"time"

	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

type IMessage interface {
	GeMessageID() string
	GetCreated() time.Time
	// GetMessageTypeName get short type name of the message - we use message short type name instead of full type name because this message in other receiver packages could have different package name
	GetMessageTypeName() string
	GetMessageFullTypeName() string
}

type Message struct {
	MessageID string    `json:"messageId,omitempty"`
	Created   time.Time `json:"created"`
	EventType string    `json:"eventType"`
}

func NewMessage(messageID string) *Message {
	return &Message{MessageID: messageID, Created: time.Now()}
}

func NewMessageWithTypeName(messageID, eventTypeName string) *Message {
	return &Message{MessageID: messageID, Created: time.Now(), EventType: eventTypeName}
}

func (m *Message) GeMessageID() string {
	return m.MessageID
}

func (m *Message) GetCreated() time.Time {
	return m.Created
}

func (m *Message) GetMessageTypeName() string {
	return typeMapper.GetTypeName(m)
}

func (m *Message) GetMessageFullTypeName() string {
	return typeMapper.GetFullTypeName(m)
}
