package fxlog

import (
	"strings"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

const (
	fieldCaller     = "caller"
	fieldCallee     = "callee"
	fieldRuntime    = "runtime"
	fieldModule     = "module"
	fieldKind       = "kind"
	fieldError      = "error"
	fieldFunction   = "function"
	fieldStacktrace = "stacktrace"
	fieldName       = "name"
	fieldType       = "type"
)

func FxLogger() fx.Option {
	return fx.WithLogger(NewCustomFxLogger)
}

// Ref: https://articles.wesionary.team/logging-interfaces-in-go-182c28be3d18

type FxCustomLogger struct {
	logger.Logger
}

func NewCustomFxLogger(log logger.Logger) fxevent.Logger {
	return &FxCustomLogger{Logger: log}
}

// Printf prits go-fxlog logs.
func (l FxCustomLogger) Printf(str string, args ...interface{}) {
	if len(args) > 0 {
		l.Debugf(str, args)
	}

	l.Debug(str)
}

// LogEvent logs the given event to the provided Zap logger.
func (l *FxCustomLogger) LogEvent(event fxevent.Event) {
	switch event.(type) {
	case *fxevent.OnStartExecuting, *fxevent.OnStartExecuted, *fxevent.OnStopExecuting, *fxevent.OnStopExecuted:
		l.logHookEvent(event)
	case *fxevent.Supplied, *fxevent.Provided, *fxevent.Replaced, *fxevent.Decorated:
		l.logProvisionEvent(event)
	case *fxevent.Run, *fxevent.Invoking, *fxevent.Invoked:
		l.logRunEvent(event)
	case *fxevent.Stopping, *fxevent.Stopped, *fxevent.RollingBack, *fxevent.RolledBack, *fxevent.Started, *fxevent.LoggerInitialized:
		l.logLifecycleEvent(event)
	}
}

func (l *FxCustomLogger) logHookEvent(event fxevent.Event) {
	switch e := event.(type) {
	case *fxevent.OnStartExecuting:
		l.Debugw("OnStart hook executing", logger.Fields{fieldCaller: e.CallerName, fieldFunction: e.FunctionName})
	case *fxevent.OnStartExecuted:
		if e.Err != nil {
			l.Errorw("OnStart hook failed",
				logger.Fields{fieldCaller: e.CallerName, fieldCallee: e.CallerName, fieldError: e.Err},
			)
		} else {
			l.Debugw("OnStart hook executed", logger.Fields{fieldCaller: e.CallerName, fieldCallee: e.FunctionName, fieldRuntime: e.Runtime.String()})
		}
	case *fxevent.OnStopExecuting:
		l.Debugw("OnStop hook executing", logger.Fields{fieldCallee: e.FunctionName, fieldCaller: e.CallerName})
	case *fxevent.OnStopExecuted:
		if e.Err != nil {
			l.Errorw("OnStop hook failed",
				logger.Fields{fieldCaller: e.CallerName, fieldCallee: e.CallerName, fieldError: e.Err},
			)
		} else {
			l.Debugw("OnStop hook executed", logger.Fields{fieldCaller: e.CallerName, fieldCallee: e.FunctionName, fieldRuntime: e.Runtime.String()})
		}
	}
}

func (l *FxCustomLogger) logProvisionEvent(event fxevent.Event) {
	switch e := event.(type) {
	case *fxevent.Supplied:
		l.logSupplied(e)
	case *fxevent.Provided:
		l.logProvided(e)
	case *fxevent.Replaced:
		l.logReplaced(e)
	case *fxevent.Decorated:
		l.logDecorated(e)
	}
}

func (l *FxCustomLogger) logSupplied(e *fxevent.Supplied) {
	if e.Err != nil {
		l.Errorw(
			"error encountered while applying options",
			logger.Fields{
				fieldType:       e.TypeName,
				fieldStacktrace: e.StackTrace,
				fieldModule:     e.ModuleName,
				fieldError:      e.Err,
			},
		)
	} else {
		l.Debugw("supplied", logger.Fields{fieldType: e.TypeName, fieldStacktrace: e.StackTrace, fieldModule: e.ModuleName})
	}
}

func (l *FxCustomLogger) logProvided(e *fxevent.Provided) {
	for _, rtype := range e.OutputTypeNames {
		l.Debugw(
			"provided",
			logger.Fields{
				"constructor":   e.ConstructorName,
				fieldStacktrace: e.StackTrace,
				fieldModule:     e.ModuleName,
				fieldType:       rtype,
				"private":       e.Private,
			},
		)
	}

	if e.Err != nil {
		l.Errorw("error encountered while applying options",
			logger.Fields{fieldModule: e.ModuleName, fieldStacktrace: e.StackTrace, fieldError: e.Err},
		)
	}
}

func (l *FxCustomLogger) logReplaced(e *fxevent.Replaced) {
	for _, rtype := range e.OutputTypeNames {
		l.Debugw("replaced", logger.Fields{fieldStacktrace: e.StackTrace, fieldModule: e.ModuleName, fieldType: rtype})
	}

	if e.Err != nil {
		l.Errorw("error encountered while replacing",
			logger.Fields{fieldModule: e.ModuleName, fieldStacktrace: e.StackTrace, fieldError: e.Err},
		)
	}
}

func (l *FxCustomLogger) logDecorated(e *fxevent.Decorated) {
	for _, rtype := range e.OutputTypeNames {
		l.Debugw(
			"decorated",
			logger.Fields{
				"decorator":     e.DecoratorName,
				fieldStacktrace: e.StackTrace,
				fieldModule:     e.ModuleName,
				fieldType:       rtype,
			},
		)
	}

	if e.Err != nil {
		l.Errorw("error encountered while applying options",
			logger.Fields{fieldModule: e.ModuleName, fieldStacktrace: e.StackTrace, fieldError: e.Err},
		)
	}
}

func (l *FxCustomLogger) logRunEvent(event fxevent.Event) {
	switch e := event.(type) {
	case *fxevent.Run:
		if e.Err != nil {
			l.Errorw("error returned",
				logger.Fields{fieldModule: e.ModuleName, fieldName: e.Name, fieldKind: e.Kind, fieldError: e.Err},
			)
		} else {
			l.Debugw("run", logger.Fields{fieldModule: e.ModuleName, fieldName: e.Name, fieldKind: e.Kind})
		}
	case *fxevent.Invoking:
		// Do not log stack as it will make logs hard to read.
		l.Debugw("invoking", logger.Fields{fieldModule: e.ModuleName, fieldFunction: e.FunctionName})
	case *fxevent.Invoked:
		if e.Err != nil {
			l.Errorw("invoke failed",
				logger.Fields{fieldError: e.Err, "stack": e.Trace, fieldFunction: e.FunctionName, fieldModule: e.ModuleName},
			)
		}
	}
}

func (l *FxCustomLogger) logLifecycleEvent(event fxevent.Event) {
	switch e := event.(type) {
	case *fxevent.Stopping:
		l.Debugw("received signal", logger.Fields{"signal": strings.ToUpper(e.Signal.String())})
	case *fxevent.Stopped:
		if e.Err != nil {
			l.Errorw("stop failed",
				logger.Fields{fieldError: e.Err},
			)
		}
	case *fxevent.RollingBack:
		l.Errorw("start failed, rolling back",
			logger.Fields{fieldError: e.StartErr},
		)
	case *fxevent.RolledBack:
		if e.Err != nil {
			l.Errorw("rollback failed",
				logger.Fields{fieldError: e.Err},
			)
		}
	case *fxevent.Started, *fxevent.LoggerInitialized:
		l.logStartupEvent(e)
	}
}

func (l *FxCustomLogger) logStartupEvent(event fxevent.Event) {
	switch e := event.(type) {
	case *fxevent.Started:
		if e.Err != nil {
			l.Errorw("start failed",
				logger.Fields{fieldError: e.Err},
			)
		} else {
			l.Debug("started")
		}
	case *fxevent.LoggerInitialized:
		if e.Err != nil {
			l.Errorw("custom logger initialization failed",
				logger.Fields{fieldError: e.Err},
			)
		} else {
			l.Debugw("initialized custom fxevent.logger", logger.Fields{fieldFunction: e.ConstructorName})
		}
	}
}
