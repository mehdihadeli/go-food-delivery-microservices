package mongo

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
)

func DockerTestContainerOptionsDecorator(ctx context.Context, t *testing.T) interface{} {
	t.Helper()

	return func(_ *mongodb.MongoOptions, _ logger.Logger) (*mongodb.MongoOptions, error) {
		return NewMongoDockerTest().PopulateContainerOptions(ctx, t)
	}
}
