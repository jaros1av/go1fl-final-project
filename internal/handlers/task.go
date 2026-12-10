package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/jaros1av/final-project/internal/api"
	"github.com/jaros1av/final-project/internal/db"
)

func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	api.WriteJson(w, task)
}

func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		api.WriteJson(w, map[string]string{"error": "ошибка парсинга JSON: " + err.Error()})
		return
	}

	if task.ID == "" {
		api.WriteJson(w, map[string]string{"error": "не указан идентификатор"})
		return
	}

	if task.Title == "" {
		api.WriteJson(w, map[string]string{"error": "не указан заголовок задачи"})
		return
	}

	if err := api.CheckDate(&task); err != nil {
		api.WriteJson(w, map[string]string{"error": err.Error()})
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		api.WriteJson(w, map[string]string{"error": err.Error()})
		return
	}

	api.WriteJson(w, map[string]string{})
}
