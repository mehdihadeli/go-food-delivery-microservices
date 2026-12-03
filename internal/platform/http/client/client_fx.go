package client

import "go.uber.org/fx"

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
func Module() fx.Option {
	return fx.Module("clientfx",
		// - order is not important in provide
		// - provide can have parameter and will resolve if registered
		// - execute its func only if it requested
		fx.Provide(NewHTTPClient),
	)
}
