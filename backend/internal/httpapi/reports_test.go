package httpapi_test

import (
	"net/http"
	"testing"

	"stockflow/internal/domain"
)

func TestDailySales(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 100)
	a.product("B", 1000, 100)

	// Jakarta is UTC+7: 29 December there runs from 17:00Z on the 28th to 17:00Z
	// on the 29th.
	orders := []struct {
		body, createdAt string
		cancel          bool
	}{
		{`{"customer":"before","items":[{"sku":"A","qty":50}]}`, "2026-12-28T16:59:59Z", false},
		{`{"customer":"first","items":[{"sku":"A","qty":2},{"sku":"B","qty":3}]}`, "2026-12-28T17:00:00Z", false},
		{`{"customer":"last","items":[{"sku":"A","qty":1}]}`, "2026-12-29T16:59:59Z", false},
		{`{"customer":"cancelled","items":[{"sku":"B","qty":9}]}`, "2026-12-29T05:00:00Z", true},
		{`{"customer":"after","items":[{"sku":"A","qty":7}]}`, "2026-12-29T17:00:00Z", false},
	}
	for _, o := range orders {
		order := decode[domain.Order](t, a.call("POST", "/api/orders", o.body), http.StatusCreated)
		if _, err := a.pool.Exec(t.Context(), `
			UPDATE sales_orders SET created_at = $2::text::timestamptz, status = CASE WHEN $3 THEN 'CANCELLED' ELSE status END
			WHERE id = $1`, order.ID, o.createdAt, o.cancel); err != nil {
			t.Fatal(err)
		}
	}

	for path, want := range map[string]domain.DailySales{
		"?date=2026-12-29": {Date: "2026-12-29", OrderCount: 2, ItemsSold: 6, TotalSales: 3300},
		"?date=2026-12-30": {Date: "2026-12-30", OrderCount: 1, ItemsSold: 7, TotalSales: 700},
		"?date=2020-02-29": {Date: "2020-02-29"},
	} {
		if got := decode[domain.DailySales](t, a.call("GET", "/api/reports/daily-sales"+path, ""), http.StatusOK); got != want {
			t.Errorf("%s: got %+v, want %+v", path, got, want)
		}
	}
	for _, date := range []string{"29-12-2026", "2026-02-30", "today", "0000-01-01"} {
		wantError(t, a.call("GET", "/api/reports/daily-sales?date="+date, ""), http.StatusBadRequest, "VALIDATION_ERROR")
	}
}

func TestDailySalesDefaultsToToday(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 10)
	decode[domain.Order](t, a.call("POST", "/api/orders", `{"customer":"X","items":[{"sku":"A","qty":4}]}`), http.StatusCreated)
	got := decode[domain.DailySales](t, a.call("GET", "/api/reports/daily-sales", ""), http.StatusOK)
	if got.OrderCount != 1 || got.ItemsSold != 4 || got.TotalSales != 400 || got.Date == "" {
		t.Errorf("got %+v", got)
	}
}
