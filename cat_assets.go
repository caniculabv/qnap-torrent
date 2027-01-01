package main

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed assets/cat/*.png
var catIconsFS embed.FS

func catIconsHandler() http.Handler {
	sub, err := fs.Sub(catIconsFS, "assets/cat")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))
	return http.StripPrefix("/assets/cat/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=604800")
		w.Header().Set("Content-Type", "image/png")
		fileServer.ServeHTTP(w, r)
	}))
}
