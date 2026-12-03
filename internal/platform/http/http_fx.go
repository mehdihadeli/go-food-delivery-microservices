package http

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/client"
	customEcho "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/http/customecho"
	"go.uber.org/fx"
)

// Module provided to fxlog
// https://uber-go.github.io/fx/modules.html
func Module() fx.Option {
	return fx.Module("httpfx",
		// - order is not important in provide
		// - provide can have parameter and will resolve if registered
		// - execute its func only if it requested
		client.Module(),
		customEcho.Module(),
	)
}
