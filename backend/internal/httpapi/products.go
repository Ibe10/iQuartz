package httpapi

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"stockflow/internal/domain"
)

const (
	defaultLimit = 20
	maxLimit     = 100
	maxPage      = 1_000_000
)

type listResponse[T any] struct {
	Data  []T   `json:"data"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
	Total int64 `json:"total"`
}

// pageParams reads page and limit. A limit above maxLimit is lowered to it; the
// response reports the limit actually used.
func pageParams(q url.Values) (page, limit int, err error) {
	if page, err = positiveInt(q, "page", 1); err != nil {
		return 0, 0, err
	}
	if page > maxPage {
		return 0, 0, domain.Invalid("page", "is too large")
	}
	if limit, err = positiveInt(q, "limit", defaultLimit); err != nil {
		return 0, 0, err
	}
	return page, min(limit, maxLimit), nil
}

func positiveInt(q url.Values, key string, fallback int) (int, error) {
	raw := q.Get(key)
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, domain.Invalid(key, "must be a positive integer")
	}
	return n, nil
}

func (s *server) listProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, limit, err := pageParams(q)
	if err != nil {
		writeError(w, r, err)
		return
	}
	f := domain.ProductFilter{
		Search: strings.ReplaceAll(strings.TrimSpace(q.Get("search")), "\x00", ""),
		Status: q.Get("status"),
		Page:   page,
		Limit:  limit,
	}
	switch f.Status {
	case "", "active", "inactive", "low_stock":
	default:
		writeError(w, r, domain.Invalid("status", "must be active, inactive or low_stock"))
		return
	}
	products, total, err := s.store.ListProducts(r.Context(), f)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, listResponse[domain.Product]{Data: products, Page: page, Limit: limit, Total: total})
}

func (s *server) createProduct(w http.ResponseWriter, r *http.Request) {
	var in domain.ProductInput
	if err := readValid(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	p, err := s.store.CreateProduct(r.Context(), in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *server) updateProduct(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "product")
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in domain.ProductInput
	if err := readValid(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	p, err := s.store.UpdateProduct(r.Context(), id, in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *server) deleteProduct(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "product")
	if err == nil {
		err = s.store.DeleteProduct(r.Context(), id)
	}
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) adjustStock(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "product")
	if err != nil {
		writeError(w, r, err)
		return
	}
	var in domain.StockInput
	if err := readValid(w, r, &in); err != nil {
		writeError(w, r, err)
		return
	}
	p, err := s.store.AdjustStock(r.Context(), id, in)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *server) listMovements(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r, "product")
	if err != nil {
		writeError(w, r, err)
		return
	}
	movements, err := s.store.ListMovements(r.Context(), id)
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string][]domain.Movement{"data": movements})
}

func (s *server) summary(w http.ResponseWriter, r *http.Request) {
	out, err := s.store.Summary(r.Context())
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// readValid decodes the body and runs its validation.
func readValid(w http.ResponseWriter, r *http.Request, in interface{ Validate() error }) error {
	if err := readJSON(w, r, in); err != nil {
		return err
	}
	return in.Validate()
}
