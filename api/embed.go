// Package api embeds the single versioned OpenAPI source in the executable.
package api

import _ "embed"

//go:embed openapi.yaml
var contract string

// OpenAPI returns the immutable contract embedded at build time.
func OpenAPI() string { return contract }
