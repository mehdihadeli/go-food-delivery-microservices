package test

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"

	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
)

func CreateFxTestApp(
	tb fxtest.TB,
	provides []interface{},
	decorates []interface{},
	invokes []interface{},
	options []fx.Option,
	logger logger.Logger,
	environment environment.Environment,
) *fxtest.App {
	var opts []fx.Option

	opts = append(opts, fx.Provide(provides...))

	opts = append(opts, fx.Invoke(invokes...))

	opts = append(opts, fx.Decorate(decorates...))

	options = append(options, opts...)

	AppModule := fx.Module("fxtestapp",
		options...,
	)

	duration := 60 * time.Second

	// build phase of container will do in this stage, containing provides and invokes but app not started yet and will be started in the future with `fxApp.Register`
	fxApp := fxtest.New(
		tb,
		fx.StartTimeout(duration),
		config.ModuleFunc(environment),
		zap.ModuleFunc(logger),
		AppModule,

		// fx.Decorate(rabbitmq.RabbitmqContainerDecorator(tb.(*testing.T), context.Background())),
	)

	return fxApp
}
