package core

import "context"

// CommandHandler handles a command that mutates state.
// C = command type, R = result type.
type CommandHandler[C any, R any] interface {
	Handle(ctx context.Context, cmd C) (R, error)
}

// QueryHandler handles a read-only query.
// Q = query type, R = result type.
type QueryHandler[Q any, R any] interface {
	Handle(ctx context.Context, query Q) (R, error)
}

// EventPublisher is an application port for publishing domain events.
type EventPublisher interface {
	Publish(ctx context.Context, events ...any) error
}