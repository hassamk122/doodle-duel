package sql

import (
	"context"
	"fmt"

	"github.com/hassamk122/doodle_duel/internal/platform/sql/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TxRunner interface {
	RunInTx(ctx context.Context, fn func(q *store.Queries) error) error
}

type PgTxRunner struct {
	pool *pgxpool.Pool
	q    *store.Queries
}

func NewPgTxRunner(pool *pgxpool.Pool) *PgTxRunner {
	return &PgTxRunner{
		pool: pool,
		q:    store.New(pool),
	}
}

func (r *PgTxRunner) RunInTx(ctx context.Context, fn func(q *store.Queries) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin tx %w", err)
	}

	defer func() {
		_ = tx.Rollback(ctx)
	}()

	if err := fn(r.q.WithTx(tx)); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit tx %w", err)
	}

	return nil
}
