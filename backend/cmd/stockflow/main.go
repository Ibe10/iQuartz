// Command stockflow runs the StockFlow API and its database migrations.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/internal/config"
	"stockflow/internal/httpapi"
	"stockflow/internal/store"
)

const usage = "usage: stockflow serve | migrate [--seed]"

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
	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("cannot reach the database, is `docker compose up -d migrate` done? %w", err)
	}

	switch args[0] {
	case "serve":
		return serve(ctx, cfg.Addr, httpapi.New(store.New(pool)))
	case "migrate":
		return migrate(ctx, pool, slices.Contains(args[1:], "--seed"))
	default:
		return fmt.Errorf("unknown command %q; %s", args[0], usage)
	}
}

// serve runs until ctx is cancelled, then lets running requests finish.
func serve(ctx context.Context, addr string, handler http.Handler) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", addr)

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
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
