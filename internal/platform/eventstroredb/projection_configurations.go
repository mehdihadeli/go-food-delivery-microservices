package eventstroredb

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/projection"
)

type ProjectionsConfigurations struct {
	Projections []projection.IProjection
}
