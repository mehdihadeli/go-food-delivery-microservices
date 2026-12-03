package redis

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/health/contracts"
	"github.com/redis/go-redis/v9"
)

type HealthChecker struct {
	client *redis.Client
}

func NewRedisHealthChecker(client *redis.Client) contracts.Health {
	return &HealthChecker{client}
}

func (healthChecker *HealthChecker) CheckHealth(ctx context.Context) error {
	return healthChecker.client.Ping(ctx).Err()
}

func (healthChecker *HealthChecker) GetHealthName() string {
	return "redis"
}
