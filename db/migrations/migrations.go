// Package migrations embeds the versioned SQL migrations so the binary can
// apply them at deploy time without shipping a separate CLI.
package migrations

import "embed"

// FS holds the golang-migrate formatted migration files.
//
//go:embed *.sql
var FS embed.FS
