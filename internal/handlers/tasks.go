package handlers

import (
	"net/http"
	"time"

	"github.com/jaros1av/final-project/internal/api"
	"github.com/jaros1av/final-project/internal/db"
)

const MaxRows = 50

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.FormValue("search")

	tasks, err := db.Tasks(MaxRows, search)
	if err != nil {
		api.WriteJson(w, map[string]string{"error": err.Error()})
		return
	}

	api.WriteJson(w, TasksResp{Tasks: tasks})
}

func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")

	if id == "" {
		api.WriteJson(w, map[string]string{"error": "не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)

	if err != nil {
		api.WriteJson(w, map[string]string{"error": err.Error()})
		return
	}

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			api.WriteJson(w, map[string]string{"error": err.Error()})
			return
		}

		api.WriteJson(w, map[string]string{})

		return
	}

	next, err := api.NextDate(time.Now(), task.Date, task.Repeat)

	if err != nil {
		api.WriteJson(w, map[string]string{"error": err.Error()})
		return
	}

	if err := db.UpdateDate(next, id); err != nil {
		api.WriteJson(w, map[string]string{"error": err.Error()})
		return
	}

	api.WriteJson(w, map[string]string{})
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")

	if id == "" {
		api.WriteJson(w, map[string]string{"error": "не указан идентификатор"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		api.WriteJson(w, map[string]string{"error": err.Error()})
		return
	}

	api.WriteJson(w, map[string]string{})
}
