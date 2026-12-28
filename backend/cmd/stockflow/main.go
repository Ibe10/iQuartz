// Command stockflow runs the StockFlow API and its database migrations.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"slices"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/internal/config"
	"stockflow/internal/store"
)

const usage = "usage: stockflow migrate [--seed]"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, os.Args[1:]); err != nil {
		slog.Error("stockflow failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("missing command; %s", usage)
	}
	cfg := config.Load()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	switch args[0] {
	case "migrate":
		return migrate(ctx, pool, slices.Contains(args[1:], "--seed"))
	default:
		return fmt.Errorf("unknown command %q; %s", args[0], usage)
	}
}

func migrate(ctx context.Context, pool *pgxpool.Pool, withSeed bool) error {
	applied, err := store.Migrate(ctx, pool)
	if err != nil {
		return err
	}
	slog.Info("migrations done", "applied", applied)
	if !withSeed {
		return nil
	}
	seeded, err := store.Seed(ctx, pool)
	if err != nil {
		return err
	}
	slog.Info("seed done", "inserted", seeded)
	return nil
}
