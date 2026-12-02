package redis

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/redis"
)

var RedisContainerOptionsDecorator = func(t *testing.T, ctx context.Context) interface{} {
	return func(c *redis.RedisOptions, logger logger.Logger) (*redis.RedisOptions, error) {
		return NewRedisTestContainers(logger).PopulateContainerOptions(ctx, t)
	}
}
