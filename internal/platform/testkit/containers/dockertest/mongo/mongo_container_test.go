package mongo

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/external/fxlog"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/mongodb"
	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
)

func Test_Mongo_Container(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	var mongoClient *mongo.Client

	fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module(),
		fxlog.FxLogger(),
		core.Module(),
		mongodb.Module,
		fx.Decorate(DockerTestContainerOptionsDecorator(ctx, t)),
		fx.Populate(&mongoClient),
	).RequireStart()

	assert.NotNil(t, mongoClient)
}
