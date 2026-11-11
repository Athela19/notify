package migrations

import "embed"

// FS berisi seluruh migrasi SQL yang dijalankan berurutan berdasarkan nama.
//
//go:embed *.sql
var FS embed.FS
