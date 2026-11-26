package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sqlc "github.com/pl3lee/chipin/api/internal/repository/db/sqlc"
)

type Transactor interface {
	InTx(ctx context.Context, queries *sqlc.Queries, fn func(*sqlc.Queries) error) error
}

type PgxTransactor struct {
	pool *pgxpool.Pool
}

func NewPgxTransactor(pool *pgxpool.Pool) Transactor {
	return PgxTransactor{pool: pool}
}

func (t PgxTransactor) InTx(ctx context.Context, queries *sqlc.Queries, fn func(*sqlc.Queries) error) error {
	tx, err := t.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := fn(queries.WithTx(tx)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
