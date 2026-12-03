package fxapp

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	logConfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/external/fxlog"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/logrous"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/models"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"
	"go.uber.org/fx"
)

func CreateFxApp(
	app *application,
) *fx.App {
	var opts []fx.Option

	opts = append(opts, fx.Provide(app.provides...), fx.Decorate(app.decorates...), fx.Invoke(app.invokes...))

	app.options = append(app.options, opts...)

	AppModule := fx.Module("fxapp",
		app.options...,
	)

	var logModule fx.Option

	logOption, err := logConfig.ProvideLogConfig(app.environment)

	switch {
	case err != nil || logOption == nil:
		logModule = zap.ModuleFunc(app.logger)
	case logOption.LogType == models.Logrus:
		logModule = logrous.ModuleFunc(app.logger)
	default:
		logModule = zap.ModuleFunc(app.logger)
	}

	const duration = 30 * time.Second

	// build phase of container will do in this stage, containing provides and invokes but app not started yet and will be started in the future with `fxApp.Register`
	fxApp := fx.New(
		fx.StartTimeout(duration),
		config.ModuleFunc(app.environment),
		logModule,
		fxlog.FxLogger(),
		fx.ErrorHook(NewFxErrorHandler(app.logger)),
		AppModule,
	)

	return fxApp
}
