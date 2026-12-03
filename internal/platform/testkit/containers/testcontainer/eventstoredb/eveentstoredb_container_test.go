package eventstoredb

import (
	"context"
	"testing"

	"github.com/EventStore/EventStore-Client-Go/esdb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/external/fxlog"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
)

func Test_Custom_EventStoreDB_Container(t *testing.T) {
	t.Parallel()

	var esdbClient *esdb.Client

	ctx := context.Background()

	fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module(),
		fxlog.FxLogger(),
		core.Module(),
		eventstroredb.ModuleFunc(func() {
		}),
		fx.Decorate(ContainerOptionsDecorator(ctx, t)),
		fx.Populate(&esdbClient),
	).RequireStart()
}
