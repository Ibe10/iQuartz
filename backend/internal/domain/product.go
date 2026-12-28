package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

const (
	// LowStockThreshold is the highest stock level that still counts as low.
	LowStockThreshold = 10
	// MaxInt is the largest value of a PostgreSQL INTEGER column.
	MaxInt = 1<<31 - 1
	// MaxQty caps one movement or order line; it also keeps order totals far
	// from overflowing.
	MaxQty = 1_000_000

	maxSKULen  = 64
	maxTextLen = 200
)

// Product is a product as returned by the API.
type Product struct {
	ID             int64      `json:"id"`
	SKU            string     `json:"sku"`
	Name           string     `json:"name"`
	Price          int64      `json:"price"`
	Stock          int64      `json:"stock"`
	IsActive       bool       `json:"is_active"`
	CreatedAt      time.Time  `json:"created_at"`
	LastMovementAt *time.Time `json:"last_movement_at"`
}

// ProductInput is the body for creating or updating a product. Pointers tell a
// missing value apart from zero.
type ProductInput struct {
	SKU      string `json:"sku"`
	Name     string `json:"name"`
	Price    *int64 `json:"price"`
	IsActive *bool  `json:"is_active"`
	// Stock is the optional opening stock. It is only used on create; afterwards
	// stock changes through movements alone.
	Stock *int64 `json:"stock"`
}

// Validate trims the text fields and reports every problem at once.
func (in *ProductInput) Validate() error {
	var errs ValidationError
	in.SKU = errs.text("sku", in.SKU, maxSKULen, true)
	in.Name = errs.text("name", in.Name, maxTextLen, true)
	switch {
	case in.Price == nil:
		errs.add("price", "is required")
	case *in.Price < 0:
		errs.add("price", "must be 0 or more")
	case *in.Price > MaxInt:
		errs.add("price", "must be at most %d", MaxInt)
	}
	if in.Stock != nil && (*in.Stock < 0 || *in.Stock > MaxQty) {
		errs.add("stock", "must be between 0 and %d", MaxQty)
	}
	return errs.orNil()
}

// ProductFilter selects products in the list.
type ProductFilter struct {
	Search string
	Status string // "", "active", "inactive" or "low_stock"
	Page   int
	Limit  int
}

// Summary is the data behind the dashboard cards; it covers all products.
type Summary struct {
	TotalProducts   int64 `json:"total_products"`
	ActiveProducts  int64 `json:"active_products"`
	TotalStockValue int64 `json:"total_stock_value"`
	LowStockCount   int64 `json:"low_stock_count"`
}

// Directions of a stock movement.
const (
	MovementIn  = "in"
	MovementOut = "out"
)

// Movement is one line of a product's stock history.
type Movement struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"product_id"`
	Type      string    `json:"type"`
	Qty       int64     `json:"qty"`
	Note      *string   `json:"note"`
	OrderID   *int64    `json:"order_id"`
	CreatedAt time.Time `json:"created_at"`
}

// StockInput is the body of a manual stock adjustment.
type StockInput struct {
	Type string `json:"type"`
	Qty  *int64 `json:"qty"`
	Note string `json:"note"`
}

// Validate trims the note and reports every problem at once.
func (in *StockInput) Validate() error {
	var errs ValidationError
	if in.Type != MovementIn && in.Type != MovementOut {
		errs.add("type", `must be "in" or "out"`)
	}
	errs.qty("qty", in.Qty)
	in.Note = errs.text("note", in.Note, maxTextLen, false)
	return errs.orNil()
}

func (e *ValidationError) qty(field string, qty *int64) {
	switch {
	case qty == nil:
		e.add(field, "is required")
	case *qty <= 0:
		e.add(field, "must be greater than 0")
	case *qty > MaxQty:
		e.add(field, "must be at most %d", MaxQty)
	}
}

func (e *ValidationError) text(field, value string, maxLen int, required bool) string {
	value = strings.TrimSpace(value)
	switch {
	case required && value == "":
		e.add(field, "is required")
	case utf8.RuneCountInString(value) > maxLen:
		e.add(field, "must be at most %d characters", maxLen)
	case strings.ContainsRune(value, 0): // PostgreSQL TEXT cannot store NUL
		e.add(field, "contains an invalid character")
	}
	return value
}
