package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router) {
	r.Get("/api/nextdate", NextDateHandler)
	r.Get("/api/tasks", TasksHandler)
	r.Post("/api/task", AddTaskHandler)
	r.Handle("/*", http.FileServer(http.Dir("./web")))
}
