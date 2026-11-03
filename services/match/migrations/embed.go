package migrations

import "embed"

// FS contains the versioned SQL migrations for the Player service.
//
//go:embed *.sql
var FS embed.FS
