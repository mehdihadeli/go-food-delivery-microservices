package serializer

import "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core/metadata"

type MetadataSerializer interface {
	Serialize(meta metadata.Metadata) ([]byte, error)
	Deserialize(bytes []byte) (metadata.Metadata, error)
}
