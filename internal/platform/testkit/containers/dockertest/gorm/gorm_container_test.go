package gorm

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/external/fxlog"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"
	gormPostgres "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm"
	"github.com/stretchr/testify/assert"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
	"gorm.io/gorm"
)

func Test_Gorm_Container(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	var gormDB *gorm.DB

	fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module(),
		fxlog.FxLogger(),
		core.Module(),
		gormPostgres.Module(),
		fx.Decorate(DockerTestContainerOptionsDecorator(ctx, t)),
		fx.Populate(&gormDB),
	).RequireStart()

	assert.NotNil(t, gormDB)
}
