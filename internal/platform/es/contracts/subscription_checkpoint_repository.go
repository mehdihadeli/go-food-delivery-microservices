package contracts

import "context"

type SubscriptionCheckpointRepository interface {
	Load(ctx context.Context, subscriptionID string) (uint64, error)
	Store(ctx context.Context, subscriptionID string, position uint64) error
}
