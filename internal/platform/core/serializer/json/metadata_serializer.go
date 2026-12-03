package json

import (
	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/serializer"
)

type DefaultMetadataJSONSerializer struct {
	serializer serializer.Serializer
}

func NewDefaultMetadataJSONSerializer(ser serializer.Serializer) serializer.MetadataSerializer {
	return &DefaultMetadataJSONSerializer{serializer: ser}
}

func (s *DefaultMetadataJSONSerializer) Serialize(meta metadata.Metadata) ([]byte, error) {
	if meta == nil {
		return nil, nil
	}

	marshal, err := s.serializer.Marshal(meta)
	if err != nil {
		return nil, errors.WrapIf(err, "failed to marshal metadata")
	}

	return marshal, nil
}

func (s *DefaultMetadataJSONSerializer) Deserialize(bytes []byte) (metadata.Metadata, error) {
	if bytes == nil {
		return nil, nil
	}

	var meta metadata.Metadata

	err := s.serializer.Unmarshal(bytes, &meta)
	if err != nil {
		return nil, errors.WrapIf(err, "failed to unmarshal metadata")
	}

	return meta, nil
}
