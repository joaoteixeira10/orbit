// Package logging builds the server's logger (zap): JSON lines in release
// mode, readable lines otherwise, with LOG_LEVEL and LOG_FORMAT to change
// either; and gorm's logger writing through it. The same file in Orbit and
// NTE (PROJECT-BLUEPRINT §6.3; docs/LOGGING.md).
package logging

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// New is the logger for mode (GIN_MODE). level is debug, info, warn or error
// ("" = info in release, debug otherwise); format is json or text ("" = json
// in release, text otherwise).
func New(mode, level, format string) (*zap.Logger, error) {
	cfg := zap.NewDevelopmentConfig()
	if mode == "release" {
		cfg = zap.NewProductionConfig()
	}
	switch format {
	case "":
	case "json":
		cfg.Encoding = "json"
		cfg.EncoderConfig = zap.NewProductionEncoderConfig()
	case "text":
		cfg.Encoding = "console"
		cfg.EncoderConfig = zap.NewDevelopmentEncoderConfig()
	default:
		return nil, fmt.Errorf("LOG_FORMAT %q: json or text", format)
	}
	cfg.EncoderConfig.TimeKey = "ts"
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	if level != "" {
		lv, err := zapcore.ParseLevel(level)
		if err != nil {
			return nil, fmt.Errorf("LOG_LEVEL %q: debug, info, warn or error", level)
		}
		cfg.Level = zap.NewAtomicLevelAt(lv)
	}
	return cfg.Build()
}

// Gorm is gorm's logger writing through zap.L() (the logger main sets): a
// failed statement as an error, a slow one (over slow) as a warning, and
// every statement at debug when the level allows it. "Record not found" is
// expected (optional lookups) and never logged.
func Gorm(slow time.Duration) gormlogger.Interface {
	return gormLog{slow: slow}
}

type gormLog struct{ slow time.Duration }

func (g gormLog) log() *zap.Logger { return zap.L().WithOptions(zap.AddCallerSkip(3)) }

// LogMode is gorm's; the level comes from LOG_LEVEL instead.
func (g gormLog) LogMode(gormlogger.LogLevel) gormlogger.Interface { return g }

func (g gormLog) Info(_ context.Context, msg string, args ...any) {
	g.log().Sugar().Infof(msg, args...)
}

func (g gormLog) Warn(_ context.Context, msg string, args ...any) {
	g.log().Sugar().Warnf(msg, args...)
}

func (g gormLog) Error(_ context.Context, msg string, args ...any) {
	g.log().Sugar().Errorf(msg, args...)
}

func (g gormLog) Trace(_ context.Context, begin time.Time, fc func() (string, int64), err error) {
	l := zap.L()
	took := time.Since(begin)
	switch {
	case err != nil && !errors.Is(err, gorm.ErrRecordNotFound) && l.Core().Enabled(zap.ErrorLevel):
		sql, rows := fc()
		l.Error("sql", zap.Error(err), zap.Duration("latency", took), zap.Int64("rows", rows), zap.String("sql", sql))
	case g.slow > 0 && took > g.slow && l.Core().Enabled(zap.WarnLevel):
		sql, rows := fc()
		l.Warn("slow sql", zap.Duration("latency", took), zap.Int64("rows", rows), zap.String("sql", sql))
	case l.Core().Enabled(zap.DebugLevel):
		sql, rows := fc()
		l.Debug("sql", zap.Duration("latency", took), zap.Int64("rows", rows), zap.String("sql", sql))
	}
}
