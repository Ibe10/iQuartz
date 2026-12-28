package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"regexp"

	"stockflow/internal/domain"
)

const maxBodyBytes = 1 << 20

// jsonIndex rewrites the decoder's "items.0.qty" to our "items[0].qty".
var jsonIndex = regexp.MustCompile(`\.(\d+)`)

// errorBody is the single error shape of the API: {"error": {...}}.
type errorBody struct {
	Code      string              `json:"code"`
	Message   string              `json:"message"`
	Fields    []domain.FieldError `json:"fields,omitempty"`
	SKU       string              `json:"sku,omitempty"`
	Available *int64              `json:"available,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("write response", "error", err)
	}
}

// writeError maps domain errors to HTTP. Anything unknown is logged and hidden
// behind a generic 500.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		invalid      *domain.ValidationError
		notFound     *domain.NotFoundError
		conflict     *domain.ConflictError
		keyReused    *domain.KeyReusedError
		insufficient *domain.InsufficientStockError
		status       int
		body         errorBody
	)
	switch {
	case errors.As(err, &invalid):
		status = http.StatusBadRequest
		body = errorBody{Code: "VALIDATION_ERROR", Message: invalid.Error(), Fields: invalid.Fields}
	case errors.As(err, &notFound):
		status = http.StatusNotFound
		body = errorBody{Code: "NOT_FOUND", Message: notFound.Error()}
	case errors.As(err, &conflict):
		status = http.StatusConflict
		body = errorBody{Code: conflict.Code, Message: conflict.Message}
	case errors.As(err, &keyReused):
		status = http.StatusUnprocessableEntity
		body = errorBody{Code: "IDEMPOTENCY_KEY_REUSED", Message: keyReused.Error()}
	case errors.As(err, &insufficient):
		status = http.StatusConflict
		body = errorBody{
			Code: "INSUFFICIENT_STOCK", Message: insufficient.Error(),
			SKU: insufficient.SKU, Available: &insufficient.Available,
		}
	default:
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		status = http.StatusInternalServerError
		body = errorBody{Code: "INTERNAL", Message: "something went wrong, please try again"}
	}
	writeJSON(w, status, map[string]errorBody{"error": body})
}

// readJSON decodes exactly one JSON value; every failure is a ValidationError.
func readJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	if err := dec.Decode(dst); err != nil {
		var wrongType *json.UnmarshalTypeError
		if errors.As(err, &wrongType) && wrongType.Field != "" {
			return domain.Invalid(jsonIndex.ReplaceAllString(wrongType.Field, "[$1]"), "must be "+typeName(wrongType.Type.String()))
		}
		return domain.Invalid("body", "must be a valid JSON object")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return domain.Invalid("body", "must contain a single JSON object")
	}
	return nil
}

func typeName(goType string) string {
	switch goType {
	case "int64", "*int64":
		return "an integer"
	case "string":
		return "a string"
	case "bool", "*bool":
		return "true or false"
	}
	return "of the correct type"
}
