package httpapi_test

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"stockflow/internal/domain"
)

// wantUntouched checks that a rejected order left no trace.
func (a *api) wantUntouched(movements int64, stock map[string]int64) {
	a.t.Helper()
	if n := a.count(`SELECT (SELECT count(*) FROM sales_orders) + (SELECT count(*) FROM sales_order_items)`); n != 0 {
		a.t.Errorf("%d order rows were written", n)
	}
	if n := a.count(`SELECT count(*) FROM stock_movements`); n != movements {
		a.t.Errorf("movements = %d, want %d", n, movements)
	}
	for sku, want := range stock {
		if got := a.stock(sku); got != want {
			a.t.Errorf("stock of %s = %d, want %d", sku, got, want)
		}
	}
}

func TestCreateOrder(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 1500, 10)
	// The total is above 2^31 to prove it is not squeezed into 32 bits.
	a.product("B", 2_000_000_000, 5)

	r := a.call("POST", "/api/orders", `{"customer":" Toko Maju ","total":1,
		"items":[{"sku":"B","qty":2,"unit_price":1},{"sku":"A","qty":3}]}`)
	order := decode[domain.Order](t, r, http.StatusCreated)

	if order.Customer != "Toko Maju" || order.Status != domain.OrderCreated || order.CancelledAt != nil {
		t.Errorf("unexpected order: %+v", order)
	}
	if want := int64(2*2_000_000_000 + 3*1500); order.Total != want {
		t.Errorf("total = %d, want %d", order.Total, want)
	}
	wantItems := []domain.OrderItem{
		{SKU: "B", Name: "Product B", Qty: 2, UnitPrice: 2_000_000_000},
		{SKU: "A", Name: "Product A", Qty: 3, UnitPrice: 1500},
	}
	if !slices.Equal(order.Items, wantItems) {
		t.Errorf("items = %+v", order.Items)
	}
	if a.stock("A") != 7 || a.stock("B") != 3 {
		t.Errorf("stock A=%d B=%d, want 7 and 3", a.stock("A"), a.stock("B"))
	}
	if n := a.count(`SELECT count(*) FROM stock_movements WHERE type = 'out' AND order_id = $1`, order.ID); n != 2 {
		t.Errorf("order movements = %d, want 2", n)
	}
	a.wantLedgerInSync()

	// A later price change must not rewrite the sale.
	id := a.count(`SELECT id FROM products WHERE sku = 'A'`)
	decode[domain.Product](t, a.call("PUT", fmt.Sprintf("/api/products/%d", id), `{"sku":"A","name":"New","price":9}`), http.StatusOK)
	again := decode[domain.Order](t, a.call("GET", fmt.Sprintf("/api/orders/%d", order.ID), ""), http.StatusOK)
	if again.Total != order.Total || again.Items[1].UnitPrice != 1500 {
		t.Errorf("order changed after a price update: %+v", again)
	}
	wantError(t, a.call("PUT", fmt.Sprintf("/api/products/%d", id), `{"sku":"Z","name":"New","price":9}`), http.StatusConflict, "SKU_IN_USE")

	list := decode[struct {
		Data  []domain.OrderSummary
		Total int64
	}](t, a.call("GET", "/api/orders", ""), http.StatusOK)
	if list.Total != 1 || len(list.Data) != 1 || list.Data[0].ID != order.ID {
		t.Errorf("order list = %+v", list)
	}
}

func TestInsufficientOrderWritesNothing(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 10)
	a.product("B", 100, 2)

	// A alone would succeed; B must take the whole order down with it.
	e := wantError(t, a.call("POST", "/api/orders", `{"customer":"X","items":[{"sku":"A","qty":4},{"sku":"B","qty":3}]}`),
		http.StatusConflict, "INSUFFICIENT_STOCK")
	if e.Error.SKU != "B" || e.Error.Available == nil || *e.Error.Available != 2 {
		t.Errorf("unexpected error: %+v", e)
	}
	a.wantUntouched(2, map[string]int64{"A": 10, "B": 2})
}

func TestCreateOrderValidation(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 10)
	decode[domain.Product](t, a.call("POST", "/api/products", `{"sku":"OFF","name":"Off","price":1,"is_active":false}`), http.StatusCreated)

	tests := []struct {
		name, body string
		fields     []string
	}{
		{"empty body", `{}`, []string{"customer", "items"}},
		{"empty items", `{"customer":"X","items":[]}`, []string{"items"}},
		{"bad quantities", `{"customer":"X","items":[{"sku":"A","qty":0},{"sku":"B","qty":-1},{"sku":"C"}]}`,
			[]string{"items[0].qty", "items[1].qty", "items[2].qty"}},
		{"duplicate SKU", `{"customer":"X","items":[{"sku":"A","qty":1},{"sku":" A","qty":1}]}`, []string{"items[1].sku"}},
		{"unknown and inactive", `{"customer":"X","items":[{"sku":"A","qty":1},{"sku":"NOPE","qty":1},{"sku":"OFF","qty":1}]}`,
			[]string{"items[1].sku", "items[2].sku"}},
		{"fractional quantity", `{"customer":"X","items":[{"sku":"A","qty":1.5}]}`, []string{"items[0].qty"}},
		{"too many items", `{"customer":"X","items":[` + strings.Repeat(`{"sku":"A","qty":1},`, 100) + `{"sku":"A","qty":1}]}`,
			[]string{"items"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := wantError(t, a.call("POST", "/api/orders", tt.body), http.StatusBadRequest, "VALIDATION_ERROR")
			if !slices.Equal(e.fields(), tt.fields) {
				t.Errorf("fields = %v, want %v", e.fields(), tt.fields)
			}
		})
	}
	a.wantUntouched(1, map[string]int64{"A": 10})
}

func TestCancelOrder(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 10)
	a.product("B", 200, 5)
	order := decode[domain.Order](t, a.call("POST", "/api/orders",
		`{"customer":"X","items":[{"sku":"A","qty":10},{"sku":"B","qty":1}]}`), http.StatusCreated)
	path := fmt.Sprintf("/api/orders/%d", order.ID)

	cancelled := decode[domain.Order](t, a.call("POST", path+"/cancel", ""), http.StatusOK)
	if cancelled.Status != domain.OrderCancelled || cancelled.CancelledAt == nil || cancelled.Total != 1200 || len(cancelled.Items) != 2 {
		t.Errorf("unexpected order: %+v", cancelled)
	}
	wantError(t, a.call("POST", path+"/cancel", ""), http.StatusConflict, "ORDER_ALREADY_CANCELLED")
	if a.stock("A") != 10 || a.stock("B") != 5 {
		t.Errorf("stock A=%d B=%d, want 10 and 5", a.stock("A"), a.stock("B"))
	}
	a.wantLedgerInSync()

	wantError(t, a.call("GET", "/api/orders/999", ""), http.StatusNotFound, "NOT_FOUND")
	wantError(t, a.call("POST", "/api/orders/999/cancel", ""), http.StatusNotFound, "NOT_FOUND")
}

// inParallel sends n requests at once and returns their statuses.
func (a *api) inParallel(n int, send func(i int) response) []int {
	statuses := make([]int, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			statuses[i] = send(i).status
		})
	}
	close(start)
	wg.Wait()
	return statuses
}

func TestConcurrentOrdersNeverOversell(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 10)

	statuses := a.inParallel(50, func(int) response {
		return a.call("POST", "/api/orders", `{"customer":"X","items":[{"sku":"A","qty":1}]}`)
	})
	if ok, rejected := tally(statuses, 201), tally(statuses, 409); ok != 10 || rejected != 40 {
		t.Errorf("%d created and %d rejected, want 10 and 40", ok, rejected)
	}
	if got := a.stock("A"); got != 0 {
		t.Errorf("stock = %d, want 0", got)
	}
	if n := a.count(`SELECT count(*) FROM sales_orders`); n != 10 {
		t.Errorf("orders = %d, want 10", n)
	}
	a.wantLedgerInSync()
}

// Orders that list the same products in opposite order are the classic deadlock.
func TestOppositeItemOrderDoesNotDeadlock(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 1000)
	a.product("B", 100, 1000)

	statuses := a.inParallel(60, func(i int) response {
		first, second := "A", "B"
		if i%2 == 1 {
			first, second = second, first
		}
		return a.call("POST", "/api/orders", fmt.Sprintf(
			`{"customer":"X","items":[{"sku":"%s","qty":1},{"sku":"%s","qty":1}]}`, first, second))
	})
	if ok := tally(statuses, 201); ok != 60 {
		t.Errorf("%d of 60 orders succeeded: %v", ok, statuses)
	}
	if a.stock("A") != 940 || a.stock("B") != 940 {
		t.Errorf("stock A=%d B=%d, want 940 each", a.stock("A"), a.stock("B"))
	}
	a.wantLedgerInSync()
}

func TestConcurrentCancelRestoresOnce(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 10)
	order := decode[domain.Order](t, a.call("POST", "/api/orders", `{"customer":"X","items":[{"sku":"A","qty":4}]}`), http.StatusCreated)

	statuses := a.inParallel(20, func(int) response {
		return a.call("POST", fmt.Sprintf("/api/orders/%d/cancel", order.ID), "")
	})
	if ok, rejected := tally(statuses, 200), tally(statuses, 409); ok != 1 || rejected != 19 {
		t.Errorf("%d cancelled and %d rejected, want 1 and 19", ok, rejected)
	}
	if got := a.stock("A"); got != 10 {
		t.Errorf("stock = %d, want 10", got)
	}
	a.wantLedgerInSync()
}
