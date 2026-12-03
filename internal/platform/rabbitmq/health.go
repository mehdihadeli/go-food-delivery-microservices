package rabbitmq

import (
	"context"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/health/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/rabbitmq/types"
)

type gormHealthChecker struct {
	connection types.IConnection
}

func NewRabbitMQHealthChecker(connection types.IConnection) contracts.Health {
	return &gormHealthChecker{connection}
}

func (g gormHealthChecker) CheckHealth(_ context.Context) error {
	if g.connection.IsConnected() {
		return nil
	}

	return errors.New("rabbitmq is not available")
}

func (g gormHealthChecker) GetHealthName() string {
	return "rabbitmq"
}
