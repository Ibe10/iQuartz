package store

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"stockflow/internal/domain"
)

var errProductNotFound = &domain.NotFoundError{Resource: "product"}

// selectProduct derives last_movement_at from the movements table, so there is
// no second copy to keep in sync. stock_movements_product_recent_idx makes it a
// single index probe per row.
const selectProduct = `
	SELECT p.id, p.sku, p.name, p.price, p.stock, p.is_active, p.created_at,
	       (SELECT m.created_at FROM stock_movements m
	        WHERE m.product_id = p.id
	        ORDER BY m.created_at DESC, m.id DESC LIMIT 1) AS last_movement_at
	FROM products p `

// querier is satisfied by both the pool and a transaction.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func getProduct(ctx context.Context, q querier, id int64) (domain.Product, error) {
	rows, err := q.Query(ctx, selectProduct+`WHERE p.id = $1`, id)
	if err != nil {
		return domain.Product{}, err
	}
	p, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[domain.Product])
	if errors.Is(err, pgx.ErrNoRows) {
		return p, errProductNotFound
	}
	return p, err
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// ListProducts returns one page of matching products and the total match count.
func (s *Store) ListProducts(ctx context.Context, f domain.ProductFilter) ([]domain.Product, int64, error) {
	const where = `
		WHERE (p.sku ILIKE $1 OR p.name ILIKE $1)
		  AND CASE $2::text
		          WHEN 'active'    THEN p.is_active
		          WHEN 'inactive'  THEN NOT p.is_active
		          WHEN 'low_stock' THEN p.stock <= $3
		          ELSE TRUE
		      END `
	pattern := "%" + likeEscaper.Replace(f.Search) + "%"

	var total int64
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM products p `+where,
		pattern, f.Status, domain.LowStockThreshold).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.pool.Query(ctx, selectProduct+where+`ORDER BY lower(p.name), p.id LIMIT $4 OFFSET $5`,
		pattern, f.Status, domain.LowStockThreshold, f.Limit, int64(f.Page-1)*int64(f.Limit))
	if err != nil {
		return nil, 0, err
	}
	products, err := pgx.CollectRows(rows, pgx.RowToStructByPos[domain.Product])
	return products, total, err
}

// Summary aggregates over all products, active or not.
func (s *Store) Summary(ctx context.Context) (domain.Summary, error) {
	var out domain.Summary
	err := s.pool.QueryRow(ctx, `
		SELECT count(*),
		       count(*) FILTER (WHERE is_active),
		       coalesce(sum(price::bigint * stock), 0)::bigint,
		       count(*) FILTER (WHERE stock <= $1)
		FROM products`, domain.LowStockThreshold,
	).Scan(&out.TotalProducts, &out.ActiveProducts, &out.TotalStockValue, &out.LowStockCount)
	return out, err
}

// CreateProduct inserts a product. Opening stock, if any, is recorded as a
// movement so that stock always equals the sum of its history.
func (s *Store) CreateProduct(ctx context.Context, in domain.ProductInput) (domain.Product, error) {
	var p domain.Product
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id int64
		err := tx.QueryRow(ctx, `
			INSERT INTO products (sku, name, price, is_active)
			VALUES ($1, $2, $3, coalesce($4, TRUE))
			RETURNING id`, in.SKU, in.Name, in.Price, in.IsActive).Scan(&id)
		if err != nil {
			return productWriteError(err)
		}
		if in.Stock != nil && *in.Stock > 0 {
			if err := moveStock(ctx, tx, stockChange{
				productID: id, sku: in.SKU, kind: domain.MovementIn, qty: *in.Stock, note: "Initial stock",
			}); err != nil {
				return err
			}
		}
		p, err = getProduct(ctx, tx, id)
		return err
	})
	return p, err
}

// UpdateProduct changes the descriptive fields. Stock is left alone on purpose;
// is_active keeps its value when omitted.
func (s *Store) UpdateProduct(ctx context.Context, id int64, in domain.ProductInput) (domain.Product, error) {
	var p domain.Product
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `
			UPDATE products
			SET sku = $2, name = $3, price = $4, is_active = coalesce($5, is_active)
			WHERE id = $1`, id, in.SKU, in.Name, in.Price, in.IsActive)
		if err != nil {
			return productWriteError(err)
		}
		if tag.RowsAffected() == 0 {
			return errProductNotFound
		}
		p, err = getProduct(ctx, tx, id)
		return err
	})
	return p, err
}

func productWriteError(err error) error {
	switch {
	case hasCode(err, uniqueViolation):
		return &domain.ConflictError{Code: "SKU_TAKEN", Message: "another product already uses this SKU"}
	case hasCode(err, foreignKeyViolation):
		return &domain.ConflictError{Code: "SKU_IN_USE", Message: "the SKU cannot change because orders refer to it"}
	}
	return err
}

// DeleteProduct relies on the foreign keys instead of checking first: a check
// could be outdated by the time the DELETE runs.
func (s *Store) DeleteProduct(ctx context.Context, id int64) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM products WHERE id = $1`, id)
	if hasCode(err, foreignKeyViolation) {
		return &domain.ConflictError{
			Code:    "PRODUCT_HAS_HISTORY",
			Message: "the product has stock history and cannot be deleted; deactivate it instead",
		}
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errProductNotFound
	}
	return nil
}
