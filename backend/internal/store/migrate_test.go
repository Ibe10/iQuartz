package store_test

import (
	"testing"

	"stockflow/internal/store"
	"stockflow/internal/testdb"
)

func TestMigrateAndSeedAreRepeatable(t *testing.T) {
	t.Parallel()
	pool := testdb.New(t) // already migrated once
	ctx := t.Context()

	applied, err := store.Migrate(ctx, pool)
	if err != nil || len(applied) != 0 {
		t.Fatalf("second migrate: applied=%v err=%v, want nothing", applied, err)
	}
	if seeded, err := store.Seed(ctx, pool); err != nil || !seeded {
		t.Fatalf("first seed: seeded=%v err=%v", seeded, err)
	}
	if seeded, err := store.Seed(ctx, pool); err != nil || seeded {
		t.Fatalf("second seed: seeded=%v err=%v, want no-op", seeded, err)
	}
}

func TestSeedIsConsistent(t *testing.T) {
	t.Parallel()
	pool := testdb.New(t)
	ctx := t.Context()
	if _, err := store.Seed(ctx, pool); err != nil {
		t.Fatal(err)
	}

	var products, orders, wrongStock, wrongTotal int
	err := pool.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM products),
			(SELECT count(*) FROM sales_orders),
			(SELECT count(*) FROM products p WHERE p.stock <> (
				SELECT coalesce(sum(CASE type WHEN 'in' THEN qty ELSE -qty END), 0)
				FROM stock_movements WHERE product_id = p.id)),
			(SELECT count(*) FROM sales_orders o WHERE o.total IS DISTINCT FROM (
				SELECT sum(qty::bigint * unit_price) FROM sales_order_items WHERE order_id = o.id))
	`).Scan(&products, &orders, &wrongStock, &wrongTotal)
	if err != nil {
		t.Fatal(err)
	}
	if products < 12 || orders < 2 {
		t.Errorf("got %d products and %d orders, want at least 12 and 2", products, orders)
	}
	if wrongStock != 0 || wrongTotal != 0 {
		t.Errorf("%d products disagree with their movements, %d orders with their items", wrongStock, wrongTotal)
	}
}
