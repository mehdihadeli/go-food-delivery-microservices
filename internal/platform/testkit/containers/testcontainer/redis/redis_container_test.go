package redis

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/external/fxlog"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"
	redis2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/redis"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
)

func Test_Custom_Redis_Container(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	var redisClient redis.UniversalClient

	fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module(),
		fxlog.FxLogger(),
		core.Module(),
		redis2.Module,
		fx.Decorate(ContainerOptionsDecorator(ctx, t)),
		fx.Populate(&redisClient),
	).RequireStart()

	assert.NotNil(t, redisClient)
}
