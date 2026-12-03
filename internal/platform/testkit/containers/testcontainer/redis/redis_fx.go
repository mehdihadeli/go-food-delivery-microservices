package redis

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/redis"
)

func ContainerOptionsDecorator(ctx context.Context, t *testing.T) interface{} {
	t.Helper()

	return func(_ *redis.Options, logger logger.Logger) (*redis.Options, error) {
		return NewRedisTestContainers(logger).PopulateContainerOptions(ctx, t)
	}
}
