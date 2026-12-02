// Package apidocs serves offline, read-only API documentation from the executable.
package apidocs

import (
	"bytes"
	"embed"
	"net/http"
	"strings"
	"time"

	"github.com/aogallo/attendance-api/api"
)

//go:embed static/*
var assets embed.FS

// RegisterRoutes exposes only documentation and a fixed asset allowlist.
// The executable binds loopback; public deployment requires a separate exposure policy.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/docs/", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /docs/openapi.yaml", func(w http.ResponseWriter, r *http.Request) {
		headers(w, "application/yaml")
		http.ServeContent(w, r, "openapi.yaml", time.Time{}, strings.NewReader(api.OpenAPI()))
	})
	registerAsset(mux, "/docs/{$}", "index.html", "text/html; charset=utf-8")
	registerAsset(mux, "/docs/swagger-ui.css", "swagger-ui.css", "text/css; charset=utf-8")
	registerAsset(mux, "/docs/swagger-ui-bundle.js", "swagger-ui-bundle.js", "text/javascript; charset=utf-8")
	registerAsset(mux, "/docs/swagger-initializer.js", "swagger-initializer.js", "text/javascript; charset=utf-8")
}
func registerAsset(mux *http.ServeMux, pattern, name, media string) {
	// Literal embedded paths exist at compile time; never derive filesystem paths from requests.
	body, err := assets.ReadFile("static/" + name)
	if err != nil {
		panic("embedded documentation asset missing: " + name)
	}
	mux.HandleFunc("GET "+pattern, func(w http.ResponseWriter, r *http.Request) {
		headers(w, media)
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(body))
	})
}
func headers(w http.ResponseWriter, media string) {
	w.Header().Set("Content-Type", media)
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
}
