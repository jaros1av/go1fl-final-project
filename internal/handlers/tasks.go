package handlers

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jaros1av/final-project/internal/api"
	"github.com/jaros1av/final-project/internal/db"
)

const MaxRows = 50
const InternalErrText = "внутренняя ошибка"

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	search := r.FormValue("search")

	tasks, err := db.Tasks(MaxRows, search)
	if err != nil {
		api.WriteJson(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}

	api.WriteJson(w, http.StatusOK, TasksResp{Tasks: tasks})
}

func DoneTaskHandler(w http.ResponseWriter, r *http.Request) {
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

	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			if errors.Is(err, db.TaskNotFound) {
				api.WriteJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
				return
			}

			log.Printf("delete task %q: %v", id, err)

			api.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": InternalErrText})

			return
		}

		api.WriteJson(w, http.StatusOK, map[string]string{})

		return
	}

	next, err := api.NextDate(time.Now(), task.Date, task.Repeat)

	if err != nil {
		log.Printf("next date for task %q: %v", id, err)
		api.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": InternalErrText})

		return
	}

	if err := db.UpdateDate(next, id); err != nil {
		if errors.Is(err, db.TaskNotFound) {
			api.WriteJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
			return
		}

		log.Printf("update date for task %q: %v", id, err)

		api.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": InternalErrText})

		return
	}

	api.WriteJson(w, http.StatusOK, map[string]string{})
}

func DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.FormValue("id")

	if id == "" {
		api.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "не указан идентификатор"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		if errors.Is(err, db.TaskNotFound) {
			api.WriteJson(w, http.StatusNotFound, map[string]string{"error": "задача не найдена"})
			return
		}

		log.Printf("delete task %q: %v", id, err)

		api.WriteJson(w, http.StatusInternalServerError, map[string]string{"error": InternalErrText})

		return
	}

	api.WriteJson(w, http.StatusOK, map[string]string{})
}
