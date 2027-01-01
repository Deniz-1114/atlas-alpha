package core

import (
	"context"
	"fmt"
)

// Transaction represents an active database transaction.
type Transaction interface {
	Commit() error
	Rollback() error
}

// TransactionFactory creates transactions. Defined in domain, implemented by adapter.
type TransactionFactory interface {
	Begin(ctx context.Context) (Transaction, error)
}

// NoopTransaction is a no-op for testing.
type NoopTransaction struct{}

func (NoopTransaction) Commit() error   { return nil }
func (NoopTransaction) Rollback() error { return nil }

// ExecuteInTransaction wraps a function in a transaction with automatic commit/rollback.
func ExecuteInTransaction(ctx context.Context, factory TransactionFactory, fn func(ctx context.Context) error) error {
	tx, err := factory.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	if err := fn(ctx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("rollback failed: %v (original: %w)", rbErr, err)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}