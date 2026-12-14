package handlers

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/jaros1av/final-project/internal/api"
	"github.com/jaros1av/final-project/internal/db"
)

func GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")

	if id == "" {
		api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, db.TaskNotFound) {
			api.WriteJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
			return
		}

		log.Printf("get task %q: %v", id, err)

		api.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": InternalErrText})

		return
	}

	api.WriteJson(w, http.StatusOK, task)
}

func UpdateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "ошибка парсинга JSON: " + err.Error()})
		return
	}

	if task.ID == "" {
		api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "не указан идентификатор"})
		return
	}

	if task.Title == "" {
		api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "не указан заголовок задачи"})
		return
	}

	if err := api.CheckDate(&task); err != nil {
		api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		if errors.Is(err, db.TaskNotFound) {
			api.WriteJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
			return
		}

		log.Printf("update task %q: %v", task.ID, err)

		api.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": InternalErrText})

		return
	}

	api.WriteJson(w, http.StatusOK, map[string]string{})
}
