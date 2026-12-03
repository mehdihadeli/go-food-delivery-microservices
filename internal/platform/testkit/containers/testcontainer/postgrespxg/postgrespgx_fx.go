package postgrespxg

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	postgres "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgrespgx"
)

func PostgresPgxContainerOptionsDecorator(ctx context.Context, t *testing.T) interface{} {
	t.Helper()

	return func(_ *postgres.PgxOptions, logger logger.Logger) (*postgres.PgxOptions, error) {
		return NewPostgresPgxContainers(logger).PopulateContainerOptions(ctx, t)
	}
}
