package domain

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
)

type EventEnvelope struct {
	EventData interface{}
	Metadata  metadata.Metadata
}
