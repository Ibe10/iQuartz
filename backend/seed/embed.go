// Package seed embeds the demo data.
package seed

import _ "embed"

// SQL fills an empty database with demo products and orders.
//
//go:embed seed.sql
var SQL string
