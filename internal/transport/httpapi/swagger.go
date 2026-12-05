package httpapi

import (
	"embed"
	"net/http"
)

//go:embed swagger/*
var swaggerFS embed.FS

func SwaggerHandler() http.Handler {
	index, err := swaggerFS.ReadFile("swagger/index.html")
	if err != nil {
		panic(err)
	}
	spec, err := swaggerFS.ReadFile("swagger/swagger.json")
	if err != nil {
		panic(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /swagger/index.html", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(index)
	})
	mux.HandleFunc("GET /swagger/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(spec)
	})
	mux.HandleFunc("GET /swagger/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/index.html", http.StatusMovedPermanently)
	})
	return mux
}
