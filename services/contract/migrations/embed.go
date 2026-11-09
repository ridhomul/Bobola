package migrations

import "embed"

// FS embeds the SQL migration files for the Contract service.
//
//go:embed *.sql
var FS embed.FS
