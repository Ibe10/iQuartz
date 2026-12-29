// Package httpapi exposes the store as a JSON API.
package httpapi

import (
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"stockflow/internal/domain"
	"stockflow/internal/store"
)

type server struct {
	store *store.Store
}

// New returns the API handler.
func New(st *store.Store) http.Handler {
	s := &server{store: st}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /api/products", s.listProducts)
	mux.HandleFunc("POST /api/products", s.createProduct)
	mux.HandleFunc("PUT /api/products/{id}", s.updateProduct)
	mux.HandleFunc("DELETE /api/products/{id}", s.deleteProduct)
	mux.HandleFunc("POST /api/products/{id}/stock", s.adjustStock)
	mux.HandleFunc("GET /api/products/{id}/movements", s.listMovements)
	mux.HandleFunc("GET /api/summary", s.summary)
	mux.HandleFunc("GET /api/reports/daily-sales", s.dailySales)
	mux.HandleFunc("GET /api/orders", s.listOrders)
	mux.HandleFunc("POST /api/orders", s.createOrder)
	mux.HandleFunc("GET /api/orders/{id}", s.getOrder)
	mux.HandleFunc("POST /api/orders/{id}/cancel", s.cancelOrder)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, r, &domain.NotFoundError{Resource: "endpoint"})
	})

	return logRequests(mux)
}

// pathID reads {id}. Anything that cannot be an id gets the same 404 as an id
// that does not exist.
func pathID(r *http.Request, resource string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil || id < 1 {
		return 0, &domain.NotFoundError{Resource: resource}
	}
	return id, nil
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		slog.Info("request", "method", r.Method, "path", r.URL.Path,
			"status", rec.status, "ms", time.Since(start).Milliseconds())
	})
}
