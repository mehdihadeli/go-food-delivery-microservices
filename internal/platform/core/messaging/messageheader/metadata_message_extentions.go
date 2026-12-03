package messageHeader

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
)

func GetCorrelationID(m metadata.Metadata) string {
	return m.GetString(CorrelationID)
}

func SetCorrelationID(m metadata.Metadata, val string) {
	m.Set(CorrelationID, val)
}

func GetMessageID(m metadata.Metadata) string {
	return m.GetString(MessageID)
}

func SetMessageID(m metadata.Metadata, val string) {
	m.Set(MessageID, val)
}

func GetMessageName(m metadata.Metadata) string {
	return m.GetString(Name)
}

func SetMessageName(m metadata.Metadata, val string) {
	m.Set(Name, val)
}

func GetMessageType(m metadata.Metadata) string {
	return m.GetString(Type)
}

func SetMessageType(m metadata.Metadata, val string) {
	m.Set(Type, val)
}

func SetMessageContentType(m metadata.Metadata, val string) {
	m.Set(Type, val)
}

func GetMessageContentType(m metadata.Metadata) string {
	return m.GetString(ContentType)
}

func GetMessageCreated(m metadata.Metadata) time.Time {
	return m.GetTime(Created)
}

func SetMessageCreated(m metadata.Metadata, val time.Time) {
	m.Set(Created, val)
}
