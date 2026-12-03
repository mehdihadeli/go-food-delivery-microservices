package es

import (
	"context"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts"
)

type inMemorySubscriptionCheckpointRepository struct {
	checkpoints map[string]uint64
}

func NewInMemorySubscriptionCheckpointRepository() contracts.SubscriptionCheckpointRepository {
	return &inMemorySubscriptionCheckpointRepository{checkpoints: make(map[string]uint64)}
}

func (i inMemorySubscriptionCheckpointRepository) Load(_ context.Context, subscriptionID string) (uint64, error) {
	checkpoint := i.checkpoints[subscriptionID]
	if checkpoint == 0 {
		return 0, nil
	}

	return checkpoint, nil
}

func (i inMemorySubscriptionCheckpointRepository) Store(
	_ context.Context,
	subscriptionID string,
	position uint64,
) error {
	i.checkpoints[subscriptionID] = position

	return nil
}
