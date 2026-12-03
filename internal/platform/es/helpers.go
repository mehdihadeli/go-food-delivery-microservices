package es

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/es/contracts/projection"
	"go.uber.org/fx"
)

func AsProjection(handler interface{}) interface{} {
	return fx.Annotate(
		handler,
		fx.As(new(projection.IProjection)),
		fx.ResultTags(`group:"projections"`),
	)
}
