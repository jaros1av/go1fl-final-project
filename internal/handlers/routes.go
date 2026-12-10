package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router) {
	r.Get("/api/nextdate", NextDateHandler)
	r.Get("/api/tasks", TasksHandler)

	r.Route("/api/task", func(r chi.Router) {
		r.Post("/", AddTaskHandler)
		r.Get("/", GetTaskHandler)
		r.Put("/", UpdateTaskHandler)
	})

	r.Handle("/*", http.FileServer(http.Dir("./web")))
}
