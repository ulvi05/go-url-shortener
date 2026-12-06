package main

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"
)

//go:embed all:web/dist
var webDist embed.FS

func registerStatic(mux *http.ServeMux) error {
	dist, err := fs.Sub(webDist, "web/dist")
	if err != nil {
		return err
	}

	entries, err := fs.ReadDir(dist, ".")
	if err != nil {
		return err
	}

	files := http.FileServerFS(dist)
	for _, e := range entries {
		name := e.Name()
		switch {
		case name == "index.html":
			continue
		case e.IsDir() && name == "assets":
			mux.Handle("GET /assets/", immutable(files))
		case e.IsDir():
			mux.Handle(fmt.Sprintf("GET /%s/", name), files)
		default:
			mux.Handle("GET /"+name, files)
		}
	}

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, dist, "index.html")
	})
	return nil
}

func immutable(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		h.ServeHTTP(w, r)
	})
}
