// Package store is the PostgreSQL layer. Every rule that must hold under
// concurrency (stock never negative, all-or-nothing writes) is enforced here.
package store

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgreSQL error codes the store translates into domain errors.
const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

// Store runs all queries.
type Store struct {
	pool *pgxpool.Pool
}

// New returns a Store on top of pool.
func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func hasCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
