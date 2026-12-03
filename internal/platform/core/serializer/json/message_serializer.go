package json

import (
	"reflect"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/serializer"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

type DefaultMessageJSONSerializer struct {
	serializer   serializer.Serializer
	typeRegistry *typeMapper.TypeMapper
}

func NewDefaultMessageJSONSerializer(
	s serializer.Serializer,
	typeRegistry *typeMapper.TypeMapper,
) serializer.MessageSerializer {
	return &DefaultMessageJSONSerializer{serializer: s, typeRegistry: typeRegistry}
}

func (m *DefaultMessageJSONSerializer) Serialize(message types.IMessage) (*serializer.EventSerializationResult, error) {
	return m.SerializeObject(message)
}

func (m *DefaultMessageJSONSerializer) SerializeObject(
	message interface{},
) (*serializer.EventSerializationResult, error) {
	if message == nil {
		return &serializer.EventSerializationResult{Data: nil, ContentType: m.ContentType()}, nil
	}

	// we use message short type name instead of full type name because this message in other receiver packages could have different package name
	eventType := typeMapper.GetTypeName(message)

	data, err := m.serializer.Marshal(message)
	if err != nil {
		return nil, errors.WrapIff(err, "error in Marshaling: `%s`", eventType)
	}

	result := &serializer.EventSerializationResult{Data: data, ContentType: m.ContentType()}

	return result, nil
}

func (m *DefaultMessageJSONSerializer) SerializeEnvelop(
	_ types.MessageEnvelope,
) (*serializer.EventSerializationResult, error) {
	// Not implemented yet.
	panic("implement me")
}

func (m *DefaultMessageJSONSerializer) Deserialize(
	data []byte,
	messageType string,
	contentType string,
) (types.IMessage, error) {
	if data == nil {
		return nil, nil
	}

	return deserializeByTypeName[types.IMessage](
		m.typeRegistry, m.serializer, data, messageType, contentType, m.ContentType(), "message", "IMessage",
	)
}

func (m *DefaultMessageJSONSerializer) DeserializeObject(
	data []byte,
	messageType string,
	contentType string,
) (interface{}, error) {
	if data == nil {
		return nil, nil
	}

	targetMessagePointer := m.typeRegistry.InstanceByTypeName(messageType)

	if targetMessagePointer == nil {
		return nil, errors.Errorf("message type `%s` can't be instansiated", messageType)
	}

	if contentType != m.ContentType() {
		return nil, errors.Errorf("contentType: %s is not supported", contentType)
	}

	if err := m.serializer.Unmarshal(data, targetMessagePointer); err != nil {
		return nil, errors.WrapIff(err, "error in Unmarshaling: `%s`", messageType)
	}

	return targetMessagePointer, nil
}

func (m *DefaultMessageJSONSerializer) DeserializeType(
	data []byte,
	messageType reflect.Type,
	contentType string,
) (types.IMessage, error) {
	if data == nil {
		return nil, nil
	}

	if messageType == nil {
		return nil, errors.New("message type is nil")
	}

	if contentType != m.ContentType() {
		return nil, errors.Errorf("contentType: %s is not supported", contentType)
	}

	// we instantiate the concrete registered type directly instead of looking it up by its
	// short name in the global type registry, because different packages could register
	// types with the same short name (like `ProductCreatedV1` in write and read services)
	// and the registry returns the first discovered one.
	structType := messageType
	if structType.Kind() == reflect.Pointer {
		structType = structType.Elem()
	}

	if structType.Kind() != reflect.Struct {
		return nil, errors.Errorf("message type `%s` is not a struct", structType.String())
	}

	targetMessagePointer, ok := reflect.New(structType).Interface().(types.IMessage)
	if !ok {
		return nil, errors.Errorf("message type `%s` is not impelemted IMessage", structType.String())
	}

	if err := m.serializer.Unmarshal(data, targetMessagePointer); err != nil {
		return nil, errors.WrapIff(err, "error in Unmarshaling: `%s`", structType.String())
	}

	return targetMessagePointer, nil
}

func (m *DefaultMessageJSONSerializer) ContentType() string {
	return contentTypeJSON
}

func (m *DefaultMessageJSONSerializer) Serializer() serializer.Serializer {
	return m.serializer
}
