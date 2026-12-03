package empty

import (
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/models"
)

func Logger() logger.Logger {
	return &emptyLogger{}
}

type emptyLogger struct{}

func (e emptyLogger) Configure(func(internalLog interface{})) {
}

func (e emptyLogger) Debug(...interface{}) {
}

func (e emptyLogger) Debugf(string, ...interface{}) {
}

func (e emptyLogger) Debugw(string, logger.Fields) {
}

func (e emptyLogger) LogType() models.LogType {
	return models.Zap
}

func (e emptyLogger) Info(...interface{}) {
}

func (e emptyLogger) Infof(string, ...interface{}) {
}

func (e emptyLogger) Infow(string, logger.Fields) {
}

func (e emptyLogger) Warn(...interface{}) {
}

func (e emptyLogger) Warnf(string, ...interface{}) {
}

func (e emptyLogger) WarnMsg(string, error) {
}

func (e emptyLogger) Error(...interface{}) {
}

func (e emptyLogger) Errorw(string, logger.Fields) {
}

func (e emptyLogger) Errorf(string, ...interface{}) {
}

func (e emptyLogger) Err(string, error) {
}

func (e emptyLogger) Fatal(...interface{}) {
}

func (e emptyLogger) Fatalf(string, ...interface{}) {
}

func (e emptyLogger) Printf(string, ...interface{}) {
}

func (e emptyLogger) WithName(string) {
}

func (e emptyLogger) GrpcMiddlewareAccessLogger(
	string,
	time.Duration,
	map[string][]string,
	error,
) {
}

func (e emptyLogger) GrpcClientInterceptorLogger(
	string,
	interface{},
	interface{},
	time.Duration,
	map[string][]string,
	error,
) {
}
