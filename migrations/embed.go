// Package migrations embeds the authoritative SQL schema so the control-plane
// binary can apply migrations without shipping loose files.
package migrations

import "embed"

// FS contains all versioned SQL migrations in lexical order.
//
//go:embed *.sql
var FS embed.FS
