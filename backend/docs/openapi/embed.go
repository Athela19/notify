package openapi

import "embed"

//go:embed openapi.yaml components paths
var Files embed.FS
