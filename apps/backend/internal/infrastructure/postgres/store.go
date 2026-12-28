package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const uniqueViolation = "23505"

// Store runs the queries on a connection pool.
type Store struct {
	*Queries
	pool *pgxpool.Pool
}

func Connect(ctx context.Context, databaseURL string) (*Store, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("create connection pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to database: %w", err)
	}
	return &Store{Queries: New(pool), pool: pool}, nil
}

func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

func (s *Store) Close() { s.pool.Close() }

// Tx runs the queries inside a transaction.
type Tx struct {
	*Queries
	afterCommit []func()
}

// AfterCommit registers work that must not happen when the transaction is rolled back.
func (tx *Tx) AfterCommit(run func()) { tx.afterCommit = append(tx.afterCommit, run) }

// InTx commits when run returns nil and rolls back otherwise; the error of run is returned as it is.
func (s *Store) InTx(ctx context.Context, run func(tx *Tx) error) error {
	var tx *Tx
	err := pgx.BeginFunc(ctx, s.pool, func(pgxTx pgx.Tx) error {
		tx = &Tx{Queries: s.Queries.WithTx(pgxTx)}
		return run(tx)
	})
	if err != nil {
		return err
	}
	for _, runAfterCommit := range tx.afterCommit {
		runAfterCommit()
	}
	return nil
}

func IsNotFound(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == uniqueViolation
}
