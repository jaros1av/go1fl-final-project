package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router) {
	r.Handle("/*", http.FileServer(http.Dir("./web")))
}
