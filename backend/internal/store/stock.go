package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"stockflow/internal/domain"
)

// stockChange is one movement to apply.
type stockChange struct {
	productID int64
	sku       string
	kind      string // domain.MovementIn or domain.MovementOut
	qty       int64
	note      string
	orderID   *int64
}

// moveStock is the only code that changes products.stock. It updates the stock
// and writes the matching movement in the caller's transaction.
//
// The "stock >= qty" guard sits inside the UPDATE, so PostgreSQL evaluates it
// against the latest committed row while holding the row lock: concurrent
// requests cannot both take the last unit. When the guard fails the caller must
// roll back, which every caller does by returning the error.
func moveStock(ctx context.Context, tx pgx.Tx, c stockChange) error {
	delta := c.qty
	if c.kind == domain.MovementOut {
		delta = -c.qty
	}
	tag, err := tx.Exec(ctx, `
		UPDATE products SET stock = stock + $2::bigint
		WHERE id = $1 AND stock + $2::bigint BETWEEN 0 AND $3`, c.productID, delta, domain.MaxInt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		// Read under a lock so that "available" is the current value.
		var stock int64
		err := tx.QueryRow(ctx, `SELECT stock FROM products WHERE id = $1 FOR UPDATE`, c.productID).Scan(&stock)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			return errProductNotFound
		case err != nil:
			return err
		case c.kind == domain.MovementOut:
			return &domain.InsufficientStockError{SKU: c.sku, Available: stock}
		default:
			return domain.Invalid("qty", "would push the stock above the supported maximum")
		}
	}
	// clock_timestamp(), not now(): now() is the transaction start, so a
	// transaction that waited for the row lock would look older than it is.
	_, err = tx.Exec(ctx, `
		INSERT INTO stock_movements (product_id, type, qty, note, order_id, created_at)
		VALUES ($1, $2, $3, nullif($4, ''), $5, clock_timestamp())`,
		c.productID, c.kind, c.qty, c.note, c.orderID)
	return err
}

// AdjustStock applies a manual movement and returns the updated product.
func (s *Store) AdjustStock(ctx context.Context, id int64, in domain.StockInput) (domain.Product, error) {
	var p domain.Product
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Lock first: the SKU and the availability reported below then belong
		// to the same version of the row that the UPDATE sees.
		var sku string
		err := tx.QueryRow(ctx, `SELECT sku FROM products WHERE id = $1 FOR UPDATE`, id).Scan(&sku)
		if errors.Is(err, pgx.ErrNoRows) {
			return errProductNotFound
		}
		if err != nil {
			return err
		}
		if err := moveStock(ctx, tx, stockChange{
			productID: id, sku: sku, kind: in.Type, qty: *in.Qty, note: in.Note,
		}); err != nil {
			return err
		}
		p, err = getProduct(ctx, tx, id)
		return err
	})
	return p, err
}

// ListMovements returns the full history of a product, newest first.
func (s *Store) ListMovements(ctx context.Context, productID int64) ([]domain.Movement, error) {
	if _, err := getProduct(ctx, s.pool, productID); err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, product_id, type, qty, note, order_id, created_at
		FROM stock_movements
		WHERE product_id = $1
		ORDER BY created_at DESC, id DESC`, productID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Movement])
}
