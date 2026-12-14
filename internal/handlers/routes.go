package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jaros1av/final-project/internal/config"
)

func RegisterRoutes(r chi.Router, conf config.Config) {
	r.Get("/api/nextdate", NextDateHandler)
	r.Post("/api/signin", SigninHandler(conf))

	r.Get("/api/tasks", auth(conf, TasksHandler))
	r.Post("/api/task", auth(conf, AddTaskHandler))
	r.Get("/api/task", auth(conf, GetTaskHandler))
	r.Put("/api/task", auth(conf, UpdateTaskHandler))
	r.Delete("/api/task", auth(conf, DeleteTaskHandler))
	r.Post("/api/task/done", auth(conf, DoneTaskHandler))

	r.Handle("/*", http.FileServer(http.Dir("./web")))
}
