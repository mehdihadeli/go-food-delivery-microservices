package mongo

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
)

func ContainerOptionsDecorator(ctx context.Context, t *testing.T) interface{} {
	t.Helper()

	return func(_ *mongodb.MongoOptions, logger logger.Logger) (*mongodb.MongoOptions, error) {
		return NewMongoTestContainers(logger).PopulateContainerOptions(ctx, t)
	}
}
