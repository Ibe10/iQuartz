package store

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/migrations"
	"stockflow/seed"
)

// migrationLock is an arbitrary key: it makes concurrent migrators take turns.
const migrationLock = 7205113

// Migrate applies pending migrations in one transaction and returns their names.
// Running it again is a no-op.
func Migrate(ctx context.Context, pool *pgxpool.Pool) ([]string, error) {
	files, err := fs.Glob(migrations.FS, "*.sql") // sorted by name
	if err != nil {
		return nil, err
	}

	var applied []string
	err = pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, migrationLock); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			CREATE TABLE IF NOT EXISTS schema_migrations (
				name       TEXT PRIMARY KEY,
				applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
			)`); err != nil {
			return err
		}
		for _, name := range files {
			tag, err := tx.Exec(ctx,
				`INSERT INTO schema_migrations (name) VALUES ($1) ON CONFLICT DO NOTHING`, name)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				continue
			}
			sql, err := fs.ReadFile(migrations.FS, name)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(sql)); err != nil {
				return fmt.Errorf("migration %s: %w", name, err)
			}
			applied = append(applied, name)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return applied, nil
}

// Seed inserts the demo data, but only into a database that has no products or
// orders yet. It reports whether anything was inserted.
func Seed(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	seeded := false
	err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, migrationLock); err != nil {
			return err
		}
		var hasData bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM products) OR EXISTS (SELECT 1 FROM sales_orders)`,
		).Scan(&hasData); err != nil {
			return err
		}
		if hasData {
			return nil
		}
		if _, err := tx.Exec(ctx, seed.SQL); err != nil {
			return fmt.Errorf("seed: %w", err)
		}
		seeded = true
		return nil
	})
	return seeded, err
}
