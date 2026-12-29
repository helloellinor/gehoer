package main

import (
	"embed"
	"net/http"
	"path"
)

// The page where a player says yes to an app, and sees where they are
// signed in. The server has it itself, and not the game's page: it is then
// the same as the routes it asks.

//go:embed apppage
var appPageFiles embed.FS

var appPageTypes = map[string]string{
	".html": "text/html; charset=utf-8",
	".js":   "text/javascript; charset=utf-8",
	".css":  "text/css; charset=utf-8",
}

func appPage(w http.ResponseWriter, name string) {
	data, err := appPageFiles.ReadFile("apppage/" + name)
	if err != nil {
		http.Error(w, "unknown", http.StatusNotFound)
		return
	}
	h := w.Header()
	// nothing from elsewhere, and no page may lay itself over this one
	// and have «Ja» pressed through it
	h.Set("Content-Security-Policy", "default-src 'none'; "+
		"script-src 'self'; style-src 'self'; connect-src 'self'; "+
		"base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Type", appPageTypes[path.Ext(name)])
	_, _ = w.Write(data)
}
