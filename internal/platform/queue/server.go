package queue

import (
	"context"
	"fmt"

	"github.com/hibiken/asynq"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	redis2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/redis"
	"go.uber.org/fx"
)

func NewServeMux() *asynq.ServeMux {
	return asynq.NewServeMux()
}

func NewServer(config *redis2.Options, _ logger.Logger) *asynq.Server {
	return asynq.NewServer(
		asynq.RedisClientOpt{Addr: fmt.Sprintf("%s:%d", config.Host, config.Port)},
		asynq.Config{Concurrency: 10},
	)
}

func HookServer(lifecycle fx.Lifecycle, server *asynq.Server, mux *asynq.ServeMux) {
	lifecycle.Append(fx.Hook{
		OnStart: func(_ context.Context) error {
			go func() {
				if err := server.Run(mux); err != nil {
					panic(err)
				}
			}()

			return nil
		},
		OnStop: func(_ context.Context) error {
			server.Shutdown()

			return nil
		},
	})
}
