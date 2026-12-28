// Package domain holds the business types, input validation and errors. It knows
// nothing about HTTP or SQL.
package domain

import (
	"fmt"
	"strings"
)

// FieldError is one validation problem. Field uses the JSON path, e.g. "items[1].qty".
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ValidationError means the request itself is wrong; it lists every problem found.
type ValidationError struct {
	Fields []FieldError
}

func (e *ValidationError) Error() string {
	parts := make([]string, len(e.Fields))
	for i, f := range e.Fields {
		parts[i] = f.Field + " " + f.Message
	}
	return strings.Join(parts, "; ")
}

// Invalid returns a ValidationError with a single problem.
func Invalid(field, message string) *ValidationError {
	return &ValidationError{Fields: []FieldError{{Field: field, Message: message}}}
}

func (e *ValidationError) add(field, format string, args ...any) {
	e.Fields = append(e.Fields, FieldError{Field: field, Message: fmt.Sprintf(format, args...)})
}

func (e *ValidationError) orNil() error {
	if len(e.Fields) == 0 {
		return nil
	}
	return e
}

// NotFoundError means the addressed resource does not exist.
type NotFoundError struct{ Resource string }

func (e *NotFoundError) Error() string { return e.Resource + " not found" }

// ConflictError means the request is valid but the current state forbids it.
type ConflictError struct {
	Code    string
	Message string
}

func (e *ConflictError) Error() string { return e.Message }

// KeyReusedError means an idempotency key arrived again with a different request.
type KeyReusedError struct{}

func (*KeyReusedError) Error() string {
	return "this Idempotency-Key was already used for a different order"
}

// InsufficientStockError is returned when a request takes more than is in stock.
type InsufficientStockError struct {
	SKU       string
	Available int64
}

func (e *InsufficientStockError) Error() string {
	return fmt.Sprintf("insufficient stock for %s: %d available", e.SKU, e.Available)
}
