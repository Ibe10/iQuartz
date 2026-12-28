package httpapi

import (
	"net/http"

	"stockflow/internal/domain"
)

func (s *server) createOrder(w http.ResponseWriter, r *http.Request) {
	var in domain.OrderInput
	if err := readValid(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	key, err := domain.ValidateIdempotencyKey(r.Header.Get("Idempotency-Key"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	order, replayed, err := s.store.CreateOrder(r.Context(), in, key)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if replayed {
		w.Header().Set("Idempotency-Replayed", "true")
	}
	writeJSON(w, http.StatusCreated, order)
}

func (s *server) cancelOrder(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "order")
	if err != nil {
		writeError(w, r, err)
		return
	}
	order, err := s.store.CancelOrder(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *server) getOrder(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "order")
	if err != nil {
		writeError(w, r, err)
		return
	}
	order, err := s.store.GetOrder(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (s *server) listOrders(w http.ResponseWriter, r *http.Request) {
	page, limit, err := pageParams(r.URL.Query())
	if err != nil {
		writeError(w, r, err)
		return
	}
	orders, total, err := s.store.ListOrders(r.Context(), page, limit)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listResponse[domain.OrderSummary]{Data: orders, Page: page, Limit: limit, Total: total})
}
