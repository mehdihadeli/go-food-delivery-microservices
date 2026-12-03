package gorm

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	gormPostgres "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm"
)

func ContainerOptionsDecorator(ctx context.Context, t *testing.T) interface{} {
	t.Helper()

	return func(_ *gormPostgres.GormOptions, logger logger.Logger) (*gormPostgres.GormOptions, error) {
		return NewGormTestContainers(logger).PopulateContainerOptions(ctx, t)
	}
}
