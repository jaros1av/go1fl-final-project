package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/jaros1av/final-project/internal/api"
	"github.com/jaros1av/final-project/internal/db"
)

func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "ошибка обработки задачи" + err.Error()})
		return
	}

	if task.Title == "" {
		api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "заголовок должен быть установлен"})
		return
	}

	if err := api.CheckDate(&task); err != nil {
		api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		api.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	api.WriteJson(w, http.StatusOK, map[string]string{"id": strconv.FormatInt(id, 10)})
}
