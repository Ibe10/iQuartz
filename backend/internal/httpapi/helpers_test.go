package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"stockflow/internal/domain"
	"stockflow/internal/httpapi"
	"stockflow/internal/store"
	"stockflow/internal/testdb"
)

// api is a running server backed by its own empty database.
type api struct {
	t    *testing.T
	url  string
	pool *pgxpool.Pool
}

func newAPI(t *testing.T) *api {
	t.Helper()
	pool := testdb.New(t)
	srv := httptest.NewServer(httpapi.New(store.New(pool)))
	t.Cleanup(srv.Close)
	return &api{t: t, url: srv.URL, pool: pool}
}

type response struct {
	status   int
	body     []byte
	replayed bool
}

// call sends a request; body is raw JSON. Safe to use from other goroutines.
func (a *api) call(method, path, body string) response {
	a.t.Helper()
	return a.callWithKey(method, path, body, "")
}

// callWithKey is call with an Idempotency-Key header, unless key is empty.
func (a *api) callWithKey(method, path, body, key string) response {
	a.t.Helper()
	req, err := http.NewRequest(method, a.url+path, bytes.NewBufferString(body))
	if err != nil {
		a.t.Error(err)
		return response{}
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		a.t.Error(err)
		return response{}
	}
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		a.t.Error(err)
	}
	return response{status: res.StatusCode, body: raw, replayed: res.Header.Get("Idempotency-Replayed") == "true"}
}

func decode[T any](t *testing.T, r response, wantStatus int) T {
	t.Helper()
	var out T
	if r.status != wantStatus {
		t.Fatalf("status = %d, want %d; body: %s", r.status, wantStatus, r.body)
	}
	if err := json.Unmarshal(r.body, &out); err != nil {
		t.Fatalf("decode %s: %v", r.body, err)
	}
	return out
}

type apiError struct {
	Error struct {
		Code      string              `json:"code"`
		Message   string              `json:"message"`
		SKU       string              `json:"sku"`
		Available *int64              `json:"available"`
		Fields    []domain.FieldError `json:"fields"`
	} `json:"error"`
}

// wantError checks status and code and returns the envelope for further checks.
func wantError(t *testing.T, r response, status int, code string) apiError {
	t.Helper()
	e := decode[apiError](t, r, status)
	if e.Error.Code != code {
		t.Fatalf("error code = %q, want %q; body: %s", e.Error.Code, code, r.body)
	}
	return e
}

func (e apiError) fields() []string {
	var names []string
	for _, f := range e.Error.Fields {
		names = append(names, f.Field)
	}
	return names
}

// product creates a product with opening stock.
func (a *api) product(sku string, price, stock int64) domain.Product {
	a.t.Helper()
	body, _ := json.Marshal(map[string]any{"sku": sku, "name": "Product " + sku, "price": price, "stock": stock})
	return decode[domain.Product](a.t, a.call("POST", "/api/products", string(body)), http.StatusCreated)
}

// count runs a query that returns a single number.
func (a *api) count(sql string, args ...any) int64 {
	a.t.Helper()
	var n int64
	if err := a.pool.QueryRow(a.t.Context(), sql, args...).Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n
}

func (a *api) stock(sku string) int64 {
	a.t.Helper()
	return a.count(`SELECT stock FROM products WHERE sku = $1`, sku)
}

// wantLedgerInSync checks that every stock equals the sum of its movements.
func (a *api) wantLedgerInSync() {
	a.t.Helper()
	if n := a.count(`
		SELECT count(*) FROM products p WHERE p.stock <> (
			SELECT coalesce(sum(CASE type WHEN 'in' THEN qty ELSE -qty END), 0)
			FROM stock_movements WHERE product_id = p.id)`); n != 0 {
		a.t.Errorf("%d products disagree with their movement history", n)
	}
}
