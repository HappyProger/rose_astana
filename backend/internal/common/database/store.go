package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Madoha/gulder.kz/backend/internal/common/database/db"
)

// Store is the single database dependency a feature repository takes.
//
// It embeds the generated *db.Queries, so every query is reachable directly,
// and adds ExecTx for the cases that must be atomic. Features depend on this
// concrete type only through their own narrow interfaces, which keeps them
// testable without a live database.
type Store struct {
	*db.Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		Queries: db.New(pool),
		pool:    pool,
	}
}

// Pool exposes the underlying pool for health checks and migrations.
func (s *Store) Pool() *pgxpool.Pool { return s.pool }

// ExecTx runs fn inside a transaction, committing on success and rolling back
// on any error or panic.
//
// Callers receive a *db.Queries bound to the transaction, so it is impossible
// to accidentally run part of the work on a pooled connection outside it —
// which is exactly how "the order saved but its items did not" happens.
func (s *Store) ExecTx(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	// A panic mid-transaction must not leave the connection holding an open
	// transaction when it returns to the pool; re-panicking preserves the
	// original stack for the recovery middleware.
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.WithoutCancel(ctx))
			panic(p)
		}
	}()

	if err := fn(s.WithTx(tx)); err != nil {
		// Rollback runs with a cancellation-free context: if the request was
		// cancelled, the original context is already dead and the rollback
		// would be dropped, stranding the transaction until it times out.
		if rbErr := tx.Rollback(context.WithoutCancel(ctx)); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			return fmt.Errorf("%w (rollback failed: %w)", err, rbErr)
		}
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}
