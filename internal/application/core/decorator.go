package core

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
)

// loggingCommandDecorator wraps a CommandHandler with structured logging.
type loggingCommandDecorator[C any, R any] struct {
	base   CommandHandler[C, R]
	logger *zap.Logger
}

func (d *loggingCommandDecorator[C, R]) Handle(ctx context.Context, cmd C) (R, error) {
	d.logger.Info("executing command",
		zap.String("command", commandName(cmd)),
	)
	start := time.Now()

	result, err := d.base.Handle(ctx, cmd)

	if err != nil {
		d.logger.Error("command failed",
			zap.String("command", commandName(cmd)),
			zap.Duration("duration", time.Since(start)),
			zap.Error(err),
		)
	} else {
		d.logger.Info("command succeeded",
			zap.String("command", commandName(cmd)),
			zap.Duration("duration", time.Since(start)),
		)
	}
	return result, err
}

// loggingQueryDecorator wraps a QueryHandler with structured logging.
type loggingQueryDecorator[Q any, R any] struct {
	base   QueryHandler[Q, R]
	logger *zap.Logger
}

func (d *loggingQueryDecorator[Q, R]) Handle(ctx context.Context, query Q) (R, error) {
	d.logger.Debug("executing query",
		zap.String("query", commandName(query)),
	)
	start := time.Now()

	result, err := d.base.Handle(ctx, query)

	if err != nil {
		d.logger.Error("query failed",
			zap.String("query", commandName(query)),
			zap.Duration("duration", time.Since(start)),
			zap.Error(err),
		)
	} else {
		d.logger.Debug("query succeeded",
			zap.String("query", commandName(query)),
			zap.Duration("duration", time.Since(start)),
		)
	}
	return result, err
}

// metricsCommandDecorator wraps a CommandHandler with metrics recording.
type metricsCommandDecorator[C any, R any] struct {
	base CommandHandler[C, R]
}

func (d *metricsCommandDecorator[C, R]) Handle(ctx context.Context, cmd C) (R, error) {
	start := time.Now()
	result, err := d.base.Handle(ctx, cmd)
	// Record duration, success/failure in Prometheus, OpenTelemetry, etc.
	_ = time.Since(start)
	return result, err
}

// metricsQueryDecorator wraps a QueryHandler with metrics recording.
type metricsQueryDecorator[Q any, R any] struct {
	base QueryHandler[Q, R]
}

func (d *metricsQueryDecorator[Q, R]) Handle(ctx context.Context, query Q) (R, error) {
	start := time.Now()
	result, err := d.base.Handle(ctx, query)
	_ = time.Since(start)
	return result, err
}

// ApplyCommandDecorators wraps a handler with standard decorators.
func ApplyCommandDecorators[C any, R any](
	handler CommandHandler[C, R],
	logger *zap.Logger,
) CommandHandler[C, R] {
	return &loggingCommandDecorator[C, R]{
		base:   &metricsCommandDecorator[C, R]{base: handler},
		logger: logger,
	}
}

// ApplyQueryDecorators wraps a handler with standard decorators.
func ApplyQueryDecorators[Q any, R any](
	handler QueryHandler[Q, R],
	logger *zap.Logger,
) QueryHandler[Q, R] {
	return &loggingQueryDecorator[Q, R]{
		base:   &metricsQueryDecorator[Q, R]{base: handler},
		logger: logger,
	}
}

func commandName(cmd any) string {
	return fmt.Sprintf("%T", cmd)
}