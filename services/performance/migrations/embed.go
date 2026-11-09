package migrations

import "embed"

// FS contains the versioned SQL migrations for the Performance service.
//
//go:embed *.sql
var FS embed.FS
