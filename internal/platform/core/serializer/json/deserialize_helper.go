package json

import (
	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/serializer"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/reflection/typemapper"
)

const contentTypeJSON = "application/json"

// deserializeByTypeName instantiates the type registered under typeName, unmarshals data into it and returns it as T.
// kind and ifaceName are only used to build error messages (e.g. "event" / "IDomainEvent").
func deserializeByTypeName[T any](
	registry *typeMapper.TypeMapper,
	ser serializer.Serializer,
	data []byte,
	typeName string,
	contentType string,
	expectedContentType string,
	kind string,
	ifaceName string,
) (T, error) {
	var zero T

	targetPointer := typeMapper.EmptyInstanceByTypeNameAndImplementedInterface[T](registry, typeName)

	if targetPointer == nil {
		return zero, errors.Errorf(
			"%s type `%s` is not impelemted %s or can't be instansiated",
			kind,
			typeName,
			ifaceName,
		)
	}

	if contentType != expectedContentType {
		return zero, errors.Errorf("contentType: %s is not supported", contentType)
	}

	if err := ser.Unmarshal(data, targetPointer); err != nil {
		return zero, errors.WrapIff(err, "error in Unmarshaling: `%s`", typeName)
	}

	result, ok := targetPointer.(T)
	if !ok {
		return zero, errors.Errorf("%s type `%s` does not implement %s", kind, typeName, ifaceName)
	}

	return result, nil
}
