package eventstoredb

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
)

func ContainerOptionsDecorator(ctx context.Context, t *testing.T) interface{} {
	t.Helper()

	return func(c *config.EventStoreDbOptions, logger logger.Logger) (*config.EventStoreDbOptions, error) {
		newOption, err := NewEventstoreDBTestContainers(logger).PopulateContainerOptions(ctx, t)
		if err != nil {
			return nil, err
		}

		newOption.Subscription = c.Subscription

		return newOption, nil
	}
}

func ReplaceEventStoreContainerOptions(
	t *testing.T,
	options *config.EventStoreDbOptions,
	l logger.Logger,
) error {
	t.Helper()

	newOption, err := NewEventstoreDBTestContainers(l).PopulateContainerOptions(t.Context(), t)
	if err != nil {
		return err
	}

	options.HTTPPort = newOption.HTTPPort
	options.TCPPort = newOption.TCPPort
	options.Host = newOption.Host

	return nil
}
