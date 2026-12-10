package handlers

import (
	"net/http"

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
