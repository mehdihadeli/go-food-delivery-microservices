package eventstroredb

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/eventstroredb/config"

	"github.com/EventStore/EventStore-Client-Go/esdb"
)

func NewEventStoreDB(cfg *config.EventStoreDbOptions) (*esdb.Client, error) {
	settings, err := esdb.ParseConnectionString(cfg.GrpcEndPoint())
	if err != nil {
		return nil, err
	}

	return esdb.NewClient(settings)
}
