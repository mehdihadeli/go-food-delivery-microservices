package orderparams

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/projection"

	"go.uber.org/fx"
)

type OrderProjectionParams struct {
	fx.In

	Projections []projection.IProjection `group:"projections"`
}
