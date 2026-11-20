// Package openapi menyimpan satu sumber kontrak OpenAPI yang di-embed.
package openapi

import "embed"

// Files berisi openapi.yaml beserta components/ dan paths/.
//
//go:embed openapi.yaml components paths
var Files embed.FS
