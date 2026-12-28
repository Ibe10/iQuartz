// Package migrations embeds the schema files so the binary is self-contained.
package migrations

import "embed"

// FS holds the migration files, applied in file name order.
//
//go:embed *.sql
var FS embed.FS
