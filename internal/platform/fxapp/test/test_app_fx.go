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
	log logger.Logger,
	env environment.Environment,
) *fxtest.App {
	var opts []fx.Option

	opts = append(opts, fx.Provide(provides...), fx.Invoke(invokes...), fx.Decorate(decorates...))

	options = append(options, opts...)

	AppModule := fx.Module("fxtestapp",
		options...,
	)

	const duration = 60 * time.Second

	// build phase of container will do in this stage, containing provides and invokes but app not started yet and will be started in the future with `fxApp.Register`
	fxApp := fxtest.New(
		tb,
		fx.StartTimeout(duration),
		config.ModuleFunc(env),
		zap.ModuleFunc(log),
		AppModule,

		// fx.Decorate(rabbitmq.RabbitmqContainerDecorator(tb.(*testing.T), context.Background())),
	)

	return fxApp
}
