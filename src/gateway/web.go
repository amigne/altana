package main

import (
	"embed"
	"net/http"
)

//go:embed web
var web embed.FS

// serveWeb sends a file of the interface.
func serveWeb(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" {
		name = "index.html"
	}
	header := w.Header()
	header.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; "+
		"connect-src 'self'; form-action 'none'; base-uri 'none'; frame-ancestors 'none'")
	// An update of Altana replaces the files.
	header.Set("Cache-Control", "no-cache")
	http.ServeFileFS(w, r, web, "web/"+name) //nolint:gosec // The name has no slash, and web contains public files only.
}
