package test

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	"go.uber.org/fx/fxtest"
)

type ApplicationBuilder struct {
	contracts.ApplicationBuilder
	TB fxtest.TB
}

func NewTestApplicationBuilder(tb fxtest.TB) *ApplicationBuilder {
	return &ApplicationBuilder{
		TB:                 tb,
		ApplicationBuilder: fxapp.NewApplicationBuilder(environment.Test),
	}
}

func (a *ApplicationBuilder) Build() contracts.Application {
	app := NewTestApplication(
		a.TB,
		a.GetProvides(),
		a.GetDecorates(),
		a.Options(),
		a.Logger(),
		environment.Test,
	)

	return app
}
