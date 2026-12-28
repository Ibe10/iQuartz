package domain

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"time"
)

// Order statuses.
const (
	OrderCreated   = "CREATED"
	OrderCancelled = "CANCELLED"
)

const (
	maxOrderItems = 100
	// MaxOrderTotal is the largest integer JavaScript represents exactly.
	MaxOrderTotal = 1<<53 - 1
)

// OrderSummary is an order as shown in the order list.
type OrderSummary struct {
	ID          int64      `json:"id"`
	Customer    string     `json:"customer"`
	Status      string     `json:"status"`
	Total       int64      `json:"total"`
	CreatedAt   time.Time  `json:"created_at"`
	CancelledAt *time.Time `json:"cancelled_at"`
}

// Order is an order with its items.
type Order struct {
	OrderSummary
	Items []OrderItem `json:"items"`
}

// OrderItem keeps the unit price at the time of sale.
type OrderItem struct {
	SKU       string `json:"sku"`
	Name      string `json:"name"`
	Qty       int64  `json:"qty"`
	UnitPrice int64  `json:"unit_price"`
}

// OrderInput is the body for creating an order. It has no price fields: prices
// always come from the products table.
type OrderInput struct {
	Customer string           `json:"customer"`
	Items    []OrderItemInput `json:"items"`
}

// OrderItemInput is one requested line.
type OrderItemInput struct {
	SKU string `json:"sku"`
	Qty *int64 `json:"qty"`
}

// Validate checks everything that does not need the database and reports every
// problem at once.
func (in *OrderInput) Validate() error {
	var errs ValidationError
	in.Customer = errs.text("customer", in.Customer, maxTextLen, true)
	switch {
	case len(in.Items) == 0:
		errs.add("items", "must contain at least one item")
	case len(in.Items) > maxOrderItems:
		errs.add("items", "must contain at most %d items", maxOrderItems)
		return errs.orNil()
	}

	firstLine := make(map[string]int, len(in.Items))
	for i := range in.Items {
		item := &in.Items[i]
		field := fmt.Sprintf("items[%d]", i)
		item.SKU = errs.text(field+".sku", item.SKU, maxSKULen, true)
		if first, seen := firstLine[item.SKU]; seen && item.SKU != "" {
			errs.add(field+".sku", "duplicates item %d (%s); combine them into one line", first+1, item.SKU)
		} else {
			firstLine[item.SKU] = i
		}
		errs.qty(field+".qty", item.Qty)
	}
	return errs.orNil()
}

// ValidateIdempotencyKey trims the key; an empty key means none was sent.
func ValidateIdempotencyKey(key string) (string, error) {
	var errs ValidationError
	key = errs.text("Idempotency-Key", key, maxTextLen, false)
	return key, errs.orNil()
}

// Hash identifies the content of a validated order, ignoring JSON formatting.
func (in *OrderInput) Hash() ([]byte, error) {
	canonical, err := json.Marshal(in)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(canonical)
	return sum[:], nil
}

// OrderableProduct is what pricing an order needs to know about a product.
type OrderableProduct struct {
	ID       int64
	SKU      string
	Price    int64
	IsActive bool
}

// Price checks the requested items against the products found in the database
// and computes the order total.
func (in *OrderInput) Price(products map[string]OrderableProduct) (total int64, err error) {
	var errs ValidationError
	for i, item := range in.Items {
		field := fmt.Sprintf("items[%d].sku", i)
		p, found := products[item.SKU]
		switch {
		case !found:
			errs.add(field, "unknown SKU %s", item.SKU)
		case !p.IsActive:
			errs.add(field, "product %s is inactive", item.SKU)
		default:
			total += p.Price * *item.Qty // at most 100 * 2^31 * 10^6, fits int64
		}
	}
	if total > MaxOrderTotal {
		errs.add("items", "the order total is too large")
	}
	return total, errs.orNil()
}
