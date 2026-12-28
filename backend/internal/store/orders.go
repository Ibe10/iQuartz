package store

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"stockflow/internal/domain"
)

var errOrderNotFound = &domain.NotFoundError{Resource: "order"}

// CreateOrder writes the order, its items, the stock changes and the movements
// in one transaction. Any error rolls all of it back.
//
// Product rows are locked in id order before anything is written. Two orders
// that share products therefore wait for each other instead of deadlocking, no
// matter in which order their items are listed.
//
// With an idempotency key, a repeated request returns the order of the first one
// and reports replayed = true. A failed attempt rolls its key back as well, so the
// same key can be used to try again.
func (s *Store) CreateOrder(ctx context.Context, in domain.OrderInput, key string) (order domain.Order, replayed bool, err error) {
	var hash []byte
	if key != "" {
		if hash, err = in.Hash(); err != nil {
			return order, false, err
		}
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		skus := make([]string, len(in.Items))
		for i, item := range in.Items {
			skus[i] = item.SKU
		}
		products, err := lockProducts(ctx, tx, skus)
		if err != nil {
			return err
		}
		// Look for an earlier attempt before pricing: a retry must succeed even if
		// a product has been deactivated since. Identical requests lock the same
		// rows above, so by now the earlier one has finished.
		if order, replayed, err = findReplay(ctx, tx, key, hash); err != nil || replayed {
			return err
		}
		total, err := in.Price(products)
		if err != nil {
			return err
		}

		var id int64
		err = tx.QueryRow(ctx, `
			INSERT INTO sales_orders (customer, total, idempotency_key, request_hash)
			VALUES ($1, $2, nullif($3, ''), $4)
			ON CONFLICT (idempotency_key) DO NOTHING
			RETURNING id`, in.Customer, total, key, hash).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			// Another request with this key committed in the meantime. Only a
			// different request gets here, see the comment above.
			order, replayed, err = findReplay(ctx, tx, key, hash)
			return err
		}
		if err != nil {
			return err
		}
		for _, item := range in.Items {
			p := products[item.SKU]
			if err := moveStock(ctx, tx, stockChange{
				productID: p.ID, sku: p.SKU, kind: domain.MovementOut, qty: *item.Qty,
				note: fmt.Sprintf("Order #%d", id), orderID: &id,
			}); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `
				INSERT INTO sales_order_items (order_id, sku, qty, unit_price)
				VALUES ($1, $2, $3, $4)`, id, p.SKU, *item.Qty, p.Price); err != nil {
				return err
			}
		}
		order, err = getOrder(ctx, tx, id)
		return err
	})
	return order, replayed, err
}

// findReplay returns the order created earlier with this key, if there is one.
func findReplay(ctx context.Context, tx pgx.Tx, key string, hash []byte) (domain.Order, bool, error) {
	if key == "" {
		return domain.Order{}, false, nil
	}
	var id int64
	var storedHash []byte
	err := tx.QueryRow(ctx,
		`SELECT id, request_hash FROM sales_orders WHERE idempotency_key = $1`, key).Scan(&id, &storedHash)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return domain.Order{}, false, nil
	case err != nil:
		return domain.Order{}, false, err
	case !bytes.Equal(storedHash, hash):
		return domain.Order{}, false, &domain.KeyReusedError{}
	}
	order, err := getOrder(ctx, tx, id)
	return order, err == nil, err
}

// CancelOrder marks the order cancelled and puts its stock back.
//
// The status check is part of the UPDATE: of two simultaneous cancellations the
// second waits for the first, then matches no row, so stock returns only once.
func (s *Store) CancelOrder(ctx context.Context, id int64) (domain.Order, error) {
	var order domain.Order
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE sales_orders SET status = 'CANCELLED', cancelled_at = clock_timestamp()
			WHERE id = $1 AND status = 'CREATED'`, id)
		if err != nil {
			return err
		}
		order, err = getOrder(ctx, tx, id)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return &domain.ConflictError{Code: "ORDER_ALREADY_CANCELLED", Message: "the order is already cancelled"}
		}

		skus := make([]string, len(order.Items))
		for i, item := range order.Items {
			skus[i] = item.SKU
		}
		products, err := lockProducts(ctx, tx, skus)
		if err != nil {
			return err
		}
		for _, item := range order.Items {
			if err := moveStock(ctx, tx, stockChange{
				productID: products[item.SKU].ID, sku: item.SKU, kind: domain.MovementIn, qty: item.Qty,
				note: fmt.Sprintf("Order #%d cancelled", id), orderID: &id,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	return order, err
}

// lockProducts locks the rows of the given SKUs, always in id order, until the
// transaction ends. Unknown SKUs are simply missing from the result.
func lockProducts(ctx context.Context, tx pgx.Tx, skus []string) (map[string]domain.OrderableProduct, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, sku, price, is_active FROM products
		WHERE sku = ANY($1)
		ORDER BY id
		FOR UPDATE`, skus)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.OrderableProduct])
	if err != nil {
		return nil, err
	}
	products := make(map[string]domain.OrderableProduct, len(list))
	for _, p := range list {
		products[p.SKU] = p
	}
	return products, nil
}

// GetOrder returns an order with its items.
func (s *Store) GetOrder(ctx context.Context, id int64) (domain.Order, error) {
	return getOrder(ctx, s.pool, id)
}

const selectOrder = `SELECT id, customer, status, total, created_at, cancelled_at FROM sales_orders `

func getOrder(ctx context.Context, q querier, id int64) (domain.Order, error) {
	var order domain.Order
	rows, err := q.Query(ctx, selectOrder+`WHERE id = $1`, id)
	if err != nil {
		return order, err
	}
	order.OrderSummary, err = pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[domain.OrderSummary])
	if errors.Is(err, pgx.ErrNoRows) {
		return order, errOrderNotFound
	}
	if err != nil {
		return order, err
	}
	rows, err = q.Query(ctx, `
		SELECT i.sku, p.name, i.qty, i.unit_price
		FROM sales_order_items i JOIN products p USING (sku)
		WHERE i.order_id = $1
		ORDER BY i.id`, id)
	if err != nil {
		return order, err
	}
	order.Items, err = pgx.CollectRows(rows, pgx.RowToStructByPos[domain.OrderItem])
	return order, err
}

// ListOrders returns one page of orders, newest first, and the total count.
func (s *Store) ListOrders(ctx context.Context, page, limit int) ([]domain.OrderSummary, int64, error) {
	var total int64
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM sales_orders`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, selectOrder+`ORDER BY id DESC LIMIT $1 OFFSET $2`,
		limit, int64(page-1)*int64(limit))
	if err != nil {
		return nil, 0, err
	}
	orders, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.OrderSummary])
	return orders, total, err
}
