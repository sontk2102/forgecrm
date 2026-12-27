// Package migrations embeds the numbered SQL migration files so the API and
// worker binaries are self-contained.
package migrations

import "embed"

//go:embed *.sql
var Files embed.FS
