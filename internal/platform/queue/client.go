package queue

import (
	"context"
	"fmt"

	"github.com/hibiken/asynq"
	redis2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/redis"
	"go.uber.org/fx"
)

func NewClient(config *redis2.Options) *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{Addr: fmt.Sprintf("%s:%d", config.Host, config.Port)})
}

func HookClient(lifecycle fx.Lifecycle, client *asynq.Client) {
	lifecycle.Append(fx.Hook{
		OnStop: func(_ context.Context) error {
			return client.Close()
		},
	})
}
