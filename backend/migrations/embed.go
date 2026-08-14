// Package migrations embeds the SQL migration files.
//
// Embedding means the migration runner has no working-directory or path
// separator to get wrong — the same binary applies the same migrations from a
// developer's Windows shell and from a scratch container, with nothing to
// mount or copy alongside it.
//
// sqlc reads this directory too, but only looks at .sql files, so this Go file
// is invisible to it.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
