package api

import (
	"encoding/json"
	"net/http"
)

func WriteJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	if err := json.NewEncoder(w).Encode(data); err != nil { //пишем в ответ http
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
