package fxapp

import (
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/fxapp/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	loggerConfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/logrous"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/models"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"
	"go.uber.org/fx"
)

type applicationBuilder struct {
	provides    []interface{}
	decorates   []interface{}
	options     []fx.Option
	logger      logger.Logger
	environment environment.Environment
}

func NewApplicationBuilder(environments ...environment.Environment) contracts.ApplicationBuilder {
	env := environment.ConfigAppEnv(environments...)

	var appLogger logger.Logger

	logoption, err := loggerConfig.ProvideLogConfig(env)

	switch {
	case err != nil || logoption == nil:
		appLogger = zap.NewZapLogger(logoption, env)
	case logoption.LogType == models.Logrus:
		appLogger = logrous.NewLogrusLogger(logoption, env)
	default:
		appLogger = zap.NewZapLogger(logoption, env)
	}

	return &applicationBuilder{logger: appLogger, environment: env}
}

func (a *applicationBuilder) ProvideModule(module fx.Option) {
	a.options = append(a.options, module)
}

func (a *applicationBuilder) Provide(constructors ...interface{}) {
	a.provides = append(a.provides, constructors...)
}

func (a *applicationBuilder) Decorate(constructors ...interface{}) {
	a.decorates = append(a.decorates, constructors...)
}

func (a *applicationBuilder) Build() contracts.Application {
	app := NewApplication(a.provides, a.decorates, a.options, a.logger, a.environment)

	return app
}

func (a *applicationBuilder) GetProvides() []interface{} {
	return a.provides
}

func (a *applicationBuilder) GetDecorates() []interface{} {
	return a.decorates
}

func (a *applicationBuilder) Options() []fx.Option {
	return a.options
}

func (a *applicationBuilder) Logger() logger.Logger {
	return a.logger
}

func (a *applicationBuilder) Environment() environment.Environment {
	return a.environment
}
