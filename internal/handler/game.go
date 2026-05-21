package handler

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static/index.html
var gameHTML embed.FS

// Register adds HTTP handlers to mux.
func Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", Game)
	mux.HandleFunc("/", notFound)
}

// Game serves the tic-tac-toe page on GET /.
func Game(w http.ResponseWriter, r *http.Request) {
	data, err := fs.ReadFile(gameHTML, "static/index.html")
	if err != nil {
		http.Error(w, "страница игры недоступна", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func notFound(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}
