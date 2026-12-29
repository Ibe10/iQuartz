package store

import (
	"context"

	"stockflow/internal/domain"
)

// DailySales reports on one day; an empty date means today in the report time zone.
func (s *Store) DailySales(ctx context.Context, date string) (domain.DailySales, error) {
	var out domain.DailySales
	// Items are summed per order first: joining them directly would count an
	// order's total once per item.
	err := s.pool.QueryRow(ctx, `
		WITH day AS (
			SELECT coalesce(nullif($1, '')::date, (now() AT TIME ZONE $2)::date) AS value
		)
		SELECT to_char(day.value, 'YYYY-MM-DD'),
		       count(o.id),
		       coalesce(sum((SELECT sum(i.qty) FROM sales_order_items i WHERE i.order_id = o.id)), 0)::bigint,
		       coalesce(sum(o.total), 0)::bigint
		FROM day
		LEFT JOIN sales_orders o
		       ON o.status = 'CREATED'
		      AND o.created_at >= day.value::timestamp AT TIME ZONE $2
		      AND o.created_at < (day.value + 1)::timestamp AT TIME ZONE $2
		GROUP BY day.value`, date, domain.ReportTimeZone,
	).Scan(&out.Date, &out.OrderCount, &out.ItemsSold, &out.TotalSales)
	return out, err
}
