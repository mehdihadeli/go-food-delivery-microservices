package json

import (
	"reflect"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/domain"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/serializer"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

type DefaultEventJSONSerializer struct {
	serializer   serializer.Serializer
	typeRegistry *typeMapper.TypeMapper
}

func NewDefaultEventJSONSerializer(
	ser serializer.Serializer,
	typeRegistry *typeMapper.TypeMapper,
) serializer.EventSerializer {
	return &DefaultEventJSONSerializer{serializer: ser, typeRegistry: typeRegistry}
}

func (s *DefaultEventJSONSerializer) Serialize(
	event domain.IDomainEvent,
) (*serializer.EventSerializationResult, error) {
	return s.SerializeObject(event)
}

func (s *DefaultEventJSONSerializer) SerializeObject(event interface{}) (*serializer.EventSerializationResult, error) {
	if event == nil {
		return &serializer.EventSerializationResult{Data: nil, ContentType: s.ContentType()}, nil
	}

	// we use event short type name instead of full type name because this event in other receiver packages could have different package name
	eventType := typeMapper.GetTypeName(event)

	data, err := s.serializer.Marshal(event)
	if err != nil {
		return nil, errors.WrapIff(err, "error in Marshaling: `%s`", eventType)
	}

	result := &serializer.EventSerializationResult{Data: data, ContentType: s.ContentType()}

	return result, nil
}

func (s *DefaultEventJSONSerializer) Deserialize(
	data []byte,
	eventType string,
	contentType string,
) (domain.IDomainEvent, error) {
	if data == nil {
		return nil, nil
	}

	return deserializeByTypeName[domain.IDomainEvent](
		s.typeRegistry, s.serializer, data, eventType, contentType, s.ContentType(), "event", "IDomainEvent",
	)
}

func (s *DefaultEventJSONSerializer) DeserializeObject(
	data []byte,
	eventType string,
	contentType string,
) (interface{}, error) {
	if data == nil {
		return nil, nil
	}

	targetEventPointer := s.typeRegistry.InstanceByTypeName(eventType)

	if targetEventPointer == nil {
		return nil, errors.Errorf("event type `%s` can't be instansiated", eventType)
	}

	if contentType != s.ContentType() {
		return nil, errors.Errorf("contentType: %s is not supported", contentType)
	}

	if err := s.serializer.Unmarshal(data, targetEventPointer); err != nil {
		return nil, errors.WrapIff(err, "error in Unmarshaling: `%s`", eventType)
	}

	return targetEventPointer, nil
}

func (s *DefaultEventJSONSerializer) DeserializeType(
	data []byte,
	eventType reflect.Type,
	contentType string,
) (domain.IDomainEvent, error) {
	if data == nil {
		return nil, nil
	}

	// we use event short type name instead of full type name because this event in other receiver packages could have different package name
	eventTypeName := typeMapper.GetTypeName(eventType)

	return s.Deserialize(data, eventTypeName, contentType)
}

func (s *DefaultEventJSONSerializer) ContentType() string {
	return contentTypeJSON
}

func (s *DefaultEventJSONSerializer) Serializer() serializer.Serializer {
	return s.serializer
}
