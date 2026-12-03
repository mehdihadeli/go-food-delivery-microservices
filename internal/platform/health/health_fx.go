package health

import (
	"go.uber.org/fx"
)

func Module() fx.Option {
	return fx.Options(
		fx.Provide(
			NewHealthService,
			NewHealthCheckEndpoint,
		),
		fx.Invoke(func(endpoint *CheckEndpoint) {
			endpoint.RegisterEndpoints()
		}),
	)
}
