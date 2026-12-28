package httpapi_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"stockflow/internal/domain"
)

const oneOfA = `{"customer":"X","items":[{"sku":"A","qty":1}]}`

func TestConcurrentRetriesCreateOneOrder(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 10)

	responses := make([]response, 20)
	statuses := a.inParallel(len(responses), func(i int) response {
		responses[i] = a.callWithKey("POST", "/api/orders", oneOfA, "key-1")
		return responses[i]
	})
	if ok := tally(statuses, http.StatusCreated); ok != len(responses) {
		t.Fatalf("statuses = %v, want only 201", statuses)
	}
	id, originals := decode[domain.Order](t, responses[0], http.StatusCreated).ID, 0
	for _, r := range responses {
		if got := decode[domain.Order](t, r, http.StatusCreated).ID; got != id {
			t.Errorf("order id = %d, want %d", got, id)
		}
		if !r.replayed {
			originals++
		}
	}
	if originals != 1 {
		t.Errorf("%d responses were not marked as replayed, want 1", originals)
	}
	if n := a.count(`SELECT count(*) FROM sales_orders`); n != 1 || a.stock("A") != 9 {
		t.Errorf("orders = %d, stock = %d, want 1 and 9", n, a.stock("A"))
	}
	a.wantLedgerInSync()
}

func TestRetrySucceedsAfterTheProductChanged(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	p := a.product("A", 100, 1)
	first := decode[domain.Order](t, a.callWithKey("POST", "/api/orders", oneOfA, "k"), http.StatusCreated)

	// Sold out and inactive now: a new order would fail, the retry must not.
	decode[domain.Product](t, a.call("PUT", fmt.Sprintf("/api/products/%d", p.ID),
		`{"sku":"A","name":"A","price":999,"is_active":false}`), http.StatusOK)
	r := a.callWithKey("POST", "/api/orders", `{ "items":[{"qty":1,"sku":" A "}], "customer":"X" }`, "k")
	again := decode[domain.Order](t, r, http.StatusCreated)
	if !r.replayed || again.ID != first.ID || again.Total != 100 {
		t.Errorf("replayed=%v order=%+v, want order %d again", r.replayed, again, first.ID)
	}
}

func TestReusedKeyIsRejected(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 10)
	a.product("B", 100, 10)
	decode[domain.Order](t, a.callWithKey("POST", "/api/orders", oneOfA, "k"), http.StatusCreated)

	for _, body := range []string{
		`{"customer":"X","items":[{"sku":"A","qty":2}]}`,
		`{"customer":"Y","items":[{"sku":"A","qty":1}]}`,
		`{"customer":"X","items":[{"sku":"B","qty":1}]}`,
	} {
		wantError(t, a.callWithKey("POST", "/api/orders", body, "k"), http.StatusUnprocessableEntity, "IDEMPOTENCY_KEY_REUSED")
	}
	wantError(t, a.callWithKey("POST", "/api/orders", oneOfA, strings.Repeat("k", 201)), http.StatusBadRequest, "VALIDATION_ERROR")
	if a.stock("A") != 9 || a.stock("B") != 10 {
		t.Errorf("stock A=%d B=%d, want 9 and 10", a.stock("A"), a.stock("B"))
	}
}

// Two different orders racing for one key do not share product locks, so this
// exercises the unique constraint itself.
func TestDifferentOrdersRacingForOneKey(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	a.product("A", 100, 100)
	a.product("B", 100, 100)

	statuses := a.inParallel(20, func(i int) response {
		return a.callWithKey("POST", "/api/orders",
			fmt.Sprintf(`{"customer":"X","items":[{"sku":"%c","qty":1}]}`, "AB"[i%2]), "k")
	})
	if ok, reused := tally(statuses, 201), tally(statuses, 422); ok != 10 || reused != 10 {
		t.Errorf("statuses = %v, want 10x 201 and 10x 422", statuses)
	}
	if n := a.count(`SELECT count(*) FROM sales_orders`); n != 1 || a.stock("A")+a.stock("B") != 199 {
		t.Errorf("orders = %d, stock A=%d B=%d, want one order for one unit", n, a.stock("A"), a.stock("B"))
	}
	a.wantLedgerInSync()
}

func TestFailedOrderDoesNotUseUpTheKey(t *testing.T) {
	t.Parallel()
	a := newAPI(t)
	p := a.product("A", 100, 0)
	wantError(t, a.callWithKey("POST", "/api/orders", oneOfA, "k"), http.StatusConflict, "INSUFFICIENT_STOCK")

	decode[domain.Product](t, a.call("POST", fmt.Sprintf("/api/products/%d/stock", p.ID), `{"type":"in","qty":1}`), http.StatusOK)
	if r := a.callWithKey("POST", "/api/orders", oneOfA, "k"); r.status != http.StatusCreated || r.replayed {
		t.Errorf("status = %d, replayed = %v, want a new order", r.status, r.replayed)
	}
}
