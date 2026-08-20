// Package migrations embeds the .sql files in this directory so the
// compiled binary carries its own migrations - no need to ship a separate
// migrations/ folder alongside the executable in production.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
