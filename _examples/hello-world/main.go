package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte(`<!DOCTYPE html>
<html>
<head><title>Hello Cat</title></head>
<body>
  <h1>Hello World</h1>
  <img src="https://cataas.com/cat" alt="A cat" style="max-width:500px">
</body>
</html>`))
	})

	http.ListenAndServe(":3333", r)
}
