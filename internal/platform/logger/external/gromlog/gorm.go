package gromlog

import (
	"context"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	gormlogger "gorm.io/gorm/logger"
)

// Ref: https://articles.wesionary.team/logging-interfaces-in-go-182c28be3d18
// implement gorm logger Interface

type GormCustomLogger struct {
	logger.Logger
	gormlogger.Config
}

func NewGormCustomLogger(baseLogger logger.Logger) *GormCustomLogger {
	return &GormCustomLogger{
		Logger: baseLogger,
		Config: gormlogger.Config{
			LogLevel: gormlogger.Info,
		},
	}
}

// LogMode set log mode.
func (l *GormCustomLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	newlogger := *l
	newlogger.LogLevel = level

	return &newlogger
}

// Info prints info.
func (l GormCustomLogger) Info(_ context.Context, str string, args ...interface{}) {
	if l.LogLevel >= gormlogger.Info {
		l.Debugf(str, args...)
	}
}

// Warn prints warn messages.
func (l GormCustomLogger) Warn(_ context.Context, str string, args ...interface{}) {
	if l.LogLevel >= gormlogger.Warn {
		l.Warnf(str, args...)
	}
}

// Error prints error messages.
func (l GormCustomLogger) Error(_ context.Context, str string, args ...interface{}) {
	if l.LogLevel >= gormlogger.Error {
		l.Errorf(str, args...)
	}
}

// Trace prints trace messages.
func (l GormCustomLogger) Trace(
	_ context.Context,
	begin time.Time,
	fc func() (string, int64),
	_ error,
) {
	if l.LogLevel <= 0 {
		return
	}

	elapsed := time.Since(begin)

	if l.LogLevel >= gormlogger.Info {
		sql, rows := fc()
		l.Debug("[", elapsed.Milliseconds(), " ms, ", rows, " rows] ", "sql -> ", sql)

		return
	}

	if l.LogLevel >= gormlogger.Warn {
		sql, rows := fc()
		l.Logger.Warn("[", elapsed.Milliseconds(), " ms, ", rows, " rows] ", "sql -> ", sql)

		return
	}

	if l.LogLevel >= gormlogger.Error {
		sql, rows := fc()
		l.Logger.Error("[", elapsed.Milliseconds(), " ms, ", rows, " rows] ", "sql -> ", sql)

		return
	}
}
