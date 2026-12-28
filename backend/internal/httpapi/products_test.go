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

type productList struct {
	Data  []domain.Product `json:"data"`
	Page  int              `json:"page"`
	Limit int              `json:"limit"`
	Total int64            `json:"total"`
}

func TestCreateProductValidation(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	tests := []struct {
		name, body string
		fields     []string
	}{
		{"everything missing", `{}`, []string{"sku", "name", "price"}},
		{"blank text", `{"sku":"  ","name":"\t","price":1}`, []string{"sku", "name"}},
		{"negative price", `{"sku":"A","name":"A","price":-1}`, []string{"price"}},
		{"fractional price", `{"sku":"A","name":"A","price":10.5}`, []string{"price"}},
		{"price as text", `{"sku":"A","name":"A","price":"10"}`, []string{"price"}},
		{"price above INTEGER", `{"sku":"A","name":"A","price":3000000000}`, []string{"price"}},
		{"NUL character", `{"sku":"A\u0000","name":"A","price":1}`, []string{"sku"}},
		{"negative stock", `{"sku":"A","name":"A","price":1,"stock":-1}`, []string{"stock"}},
		{"not JSON", `nope`, []string{"body"}},
		{"two values", `{"sku":"A","name":"A","price":1} {}`, []string{"body"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := wantError(t, a.call("POST", "/api/products", tt.body), http.StatusBadRequest, "VALIDATION_ERROR")
			if !slices.Equal(e.fields(), tt.fields) {
				t.Errorf("fields = %v, want %v", e.fields(), tt.fields)
			}
		})
	}
	if n := a.count(`SELECT count(*) FROM products`); n != 0 {
		t.Errorf("%d products were written", n)
	}
}

func TestProductLifecycle(t *testing.T) {
	t.Parallel()
	a := newAPI(t)

	p := decode[domain.Product](t, a.call("POST", "/api/products", `{"sku":" A-1 ","name":"Soap","price":0}`), http.StatusCreated)
	if p.SKU != "A-1" || !p.IsActive || p.Stock != 0 || p.LastMovementAt != nil {
		t.Fatalf("unexpected product: %+v", p)
	}
	wantError(t, a.call("POST", "/api/products", `{"sku":"A-1","name":"Other","price":1}`), http.StatusConflict, "SKU_TAKEN")

	path := fmt.Sprintf("/api/products/%d", p.ID)
	p = decode[domain.Product](t, a.call("PUT", path, `{"sku":"A-2","name":"Soap bar","price":500,"is_active":false,"stock":99}`), http.StatusOK)
	if p.SKU != "A-2" || p.Price != 500 || p.IsActive || p.Stock != 0 {
		t.Fatalf("unexpected product after update: %+v", p)
	}
	p = decode[domain.Product](t, a.call("PUT", path, `{"sku":"A-2","name":"Soap bar","price":500}`), http.StatusOK)
	if p.IsActive {
		t.Error("omitting is_active must keep it unchanged")
	}

	if r := a.call("DELETE", path, ""); r.status != http.StatusNoContent || len(r.body) != 0 {
		t.Fatalf("delete: %d %s", r.status, r.body)
	}
	for _, r := range []response{
		a.call("DELETE", path, ""),
		a.call("PUT", path, `{"sku":"A","name":"A","price":1}`),
		a.call("POST", path+"/stock", `{"type":"in","qty":1}`),
		a.call("GET", path+"/movements", ""),
		a.call("DELETE", "/api/products/abc", ""),
		a.call("DELETE", "/api/products/99999999999", ""),
		a.call("GET", "/api/nope", ""),
	} {
		wantError(t, r, http.StatusNotFound, "NOT_FOUND")
	}
}

func TestDeleteProductWithHistoryIsRejected(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	p := a.product("A", 100, 5)

	wantError(t, a.call("DELETE", fmt.Sprintf("/api/products/%d", p.ID), ""), http.StatusConflict, "PRODUCT_HAS_HISTORY")
	if n := a.count(`SELECT count(*) FROM stock_movements`); n != 1 {
		t.Errorf("movements = %d, want 1", n)
	}
}

func TestListProducts(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("RICE-5", 100, 50)
	a.product("RICE-10", 200, 10)
	a.product("OIL_2", 300, 11)
	decode[domain.Product](t, a.call("POST", "/api/products", `{"sku":"BULB","name":"100% Bright","price":1,"is_active":false}`), http.StatusCreated)

	tests := []struct {
		query string
		want  []string
		total int64
	}{
		{"", []string{"BULB", "OIL_2", "RICE-10", "RICE-5"}, 4},
		{"?search=rice", []string{"RICE-10", "RICE-5"}, 2},
		{"?search=BRIGHT", []string{"BULB"}, 1},
		{"?search=%25", []string{"BULB"}, 1}, // a literal %, not a wildcard
		{"?search=_", []string{"OIL_2"}, 1},
		{"?search=missing", nil, 0},
		{"?status=active", []string{"OIL_2", "RICE-10", "RICE-5"}, 3},
		{"?status=inactive", []string{"BULB"}, 1},
		{"?status=low_stock", []string{"BULB", "RICE-10"}, 2},
		{"?page=2&limit=3", []string{"RICE-5"}, 4},
		{"?page=9&limit=3", nil, 4},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			r := a.call("GET", "/api/products"+tt.query, "")
			list := decode[productList](t, r, http.StatusOK)
			var got []string
			for _, p := range list.Data {
				got = append(got, p.SKU)
			}
			if !slices.Equal(got, tt.want) || list.Total != tt.total {
				t.Errorf("got %v (total %d), want %v (total %d)", got, list.Total, tt.want, tt.total)
			}
			if strings.Contains(string(r.body), `"data":null`) {
				t.Error("an empty list must be [], not null")
			}
		})
	}
	if l := decode[productList](t, a.call("GET", "/api/products?limit=5000", ""), http.StatusOK); l.Limit != 100 || l.Page != 1 {
		t.Errorf("page/limit = %d/%d, want 1/100", l.Page, l.Limit)
	}
	for _, q := range []string{"page=0", "page=x", "limit=-1", "status=odd"} {
		wantError(t, a.call("GET", "/api/products?"+q, ""), http.StatusBadRequest, "VALIDATION_ERROR")
	}

	got := decode[domain.Summary](t, a.call("GET", "/api/summary", ""), http.StatusOK)
	want := domain.Summary{TotalProducts: 4, ActiveProducts: 3, TotalStockValue: 100*50 + 200*10 + 300*11, LowStockCount: 2}
	if got != want {
		t.Errorf("summary = %+v, want %+v", got, want)
	}
}

func TestAdjustStockWritesMovementAndStock(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	p := a.product("A", 100, 0)
	path := fmt.Sprintf("/api/products/%d", p.ID)

	p = decode[domain.Product](t, a.call("POST", path+"/stock", `{"type":"in","qty":10,"note":"Delivery"}`), http.StatusOK)
	if p.Stock != 10 || p.LastMovementAt == nil {
		t.Fatalf("after in: %+v", p)
	}
	p = decode[domain.Product](t, a.call("POST", path+"/stock", `{"type":"out","qty":10}`), http.StatusOK)
	if p.Stock != 0 {
		t.Fatalf("stock = %d, want 0", p.Stock)
	}

	history := decode[struct{ Data []domain.Movement }](t, a.call("GET", path+"/movements", ""), http.StatusOK).Data
	if len(history) != 2 || history[0].Type != "out" || history[1].Type != "in" {
		t.Fatalf("history must be newest first: %+v", history)
	}
	if history[0].Note != nil || history[1].Note == nil || *history[1].Note != "Delivery" {
		t.Errorf("unexpected notes: %+v", history)
	}
	if !p.LastMovementAt.Equal(history[0].CreatedAt) {
		t.Errorf("last_movement_at = %v, want %v", p.LastMovementAt, history[0].CreatedAt)
	}
	a.wantLedgerInSync()
}

func TestAdjustStockOverdrawWritesNothing(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	p := a.product("A", 100, 3)

	e := wantError(t, a.call("POST", fmt.Sprintf("/api/products/%d/stock", p.ID), `{"type":"out","qty":4}`),
		http.StatusConflict, "INSUFFICIENT_STOCK")
	if e.Error.Available == nil || *e.Error.Available != 3 {
		t.Errorf("available = %v, want 3", e.Error.Available)
	}
	if got := a.stock("A"); got != 3 {
		t.Errorf("stock = %d, want 3", got)
	}
	if n := a.count(`SELECT count(*) FROM stock_movements`); n != 1 {
		t.Errorf("movements = %d, want only the initial one", n)
	}
}

func TestAdjustStockValidation(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	path := fmt.Sprintf("/api/products/%d/stock", a.product("A", 100, 3).ID)
	for body, field := range map[string]string{
		`{"type":"sideways","qty":1}`:  "type",
		`{"type":"in"}`:                "qty",
		`{"type":"in","qty":0}`:        "qty",
		`{"type":"out","qty":-5}`:      "qty",
		`{"type":"in","qty":1.5}`:      "qty",
		`{"type":"in","qty":99999999}`: "qty",
	} {
		e := wantError(t, a.call("POST", path, body), http.StatusBadRequest, "VALIDATION_ERROR")
		if !slices.Equal(e.fields(), []string{field}) {
			t.Errorf("%s: fields = %v, want %s", body, e.fields(), field)
		}
	}
	if got := a.stock("A"); got != 3 {
		t.Errorf("stock = %d, want 3", got)
	}
}

func TestConcurrentAdjustmentsNeverOverdraw(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	path := fmt.Sprintf("/api/products/%d/stock", a.product("A", 100, 10).ID)

	statuses := make([]int, 40)
	var wg sync.WaitGroup
	for i := range statuses {
		wg.Go(func() { statuses[i] = a.call("POST", path, `{"type":"out","qty":1}`).status })
	}
	wg.Wait()

	ok, rejected := tally(statuses, http.StatusOK), tally(statuses, http.StatusConflict)
	if ok != 10 || rejected != 30 {
		t.Errorf("%d succeeded and %d were rejected, want 10 and 30", ok, rejected)
	}
	if got := a.stock("A"); got != 0 {
		t.Errorf("stock = %d, want 0", got)
	}
	a.wantLedgerInSync()
}

func tally(statuses []int, want int) int {
	n := 0
	for _, s := range statuses {
		if s == want {
			n++
		}
	}
	return n
}
