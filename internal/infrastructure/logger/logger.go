package logger

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"anthology-dav/internal/infrastructure/config"
)

// Logger wraps zap.Logger with a simpler interface.
type Logger struct {
	*zap.Logger
	Slog *zap.SugaredLogger
}

// New creates a new logger from config.
func New(cfg config.LogConfig) (*Logger, error) {
	var zapCfg zap.Config

	switch cfg.Format {
	case "console":
		zapCfg = zap.NewDevelopmentConfig()
	default:
		zapCfg = zap.NewProductionConfig()
	}

	level, err := zapcore.ParseLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("parse log level: %w", err)
	}
	zapCfg.Level = zap.NewAtomicLevelAt(level)

	l, err := zapCfg.Build()
	if err != nil {
		return nil, fmt.Errorf("build logger: %w", err)
	}

	return &Logger{
		Logger: l,
		Slog:   l.Sugar(),
	}, nil
}

// Sync flushes any buffered log entries.
func (l *Logger) Sync() error {
	return l.Logger.Sync()
}

// With creates a child logger with additional fields.
func (l *Logger) With(fields ...interface{}) *Logger {
	// Convert fields to zap.Field slice
	zapFields := make([]zap.Field, 0, len(fields))
	for i := 0; i < len(fields); i += 2 {
		if i+1 < len(fields) {
			key, ok := fields[i].(string)
			if ok {
				zapFields = append(zapFields, zap.Any(key, fields[i+1]))
			}
		}
	}
	return &Logger{
		Logger: l.Logger.With(zapFields...),
		Slog:   l.Slog.With(fields...),
	}
}