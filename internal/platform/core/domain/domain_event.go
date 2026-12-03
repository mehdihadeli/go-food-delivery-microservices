package domain

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/events"
	expectedStreamVersion "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/models/stream_version"
	uuid "github.com/satori/go.uuid"
)

type IDomainEvent interface {
	events.IEvent
	GetAggregateID() uuid.UUID
	WithAggregate(aggregateID uuid.UUID, aggregateSequenceNumber int64) *Event
}

type Event struct {
	*events.Event
	AggregateID             uuid.UUID `json:"aggregate_id"`
	AggregateSequenceNumber int64     `json:"aggregate_sequence_number"`
}

func NewDomainEvent(eventType string) *Event {
	domainEvent := &Event{
		Event:                   events.NewEvent(eventType),
		AggregateSequenceNumber: expectedStreamVersion.NoStream.Value(),
	}
	domainEvent.Event = events.NewEvent(eventType)

	return domainEvent
}

func (d *Event) GetAggregateID() uuid.UUID {
	return d.AggregateID
}

func (d *Event) GetAggregateSequenceNumber() int64 {
	return d.AggregateSequenceNumber
}

func (d *Event) WithAggregate(
	aggregateID uuid.UUID,
	aggregateSequenceNumber int64,
) *Event {
	d.AggregateID = aggregateID
	d.AggregateSequenceNumber = aggregateSequenceNumber

	return d
}
