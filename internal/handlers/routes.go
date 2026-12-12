package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router) {
	r.Get("/api/nextdate", NextDateHandler)
	r.Get("/api/tasks", TasksHandler)

	r.Post("/api/task", AddTaskHandler)
	r.Get("/api/task", GetTaskHandler)
	r.Put("/api/task", UpdateTaskHandler)
	r.Delete("/api/task", DeleteTaskHandler)

	r.Post("/api/task/done", DoneTaskHandler)

	r.Handle("/*", http.FileServer(http.Dir("./web")))
}
