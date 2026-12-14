package api

import (
	"encoding/json"
	"log"
	"net/http"
)

func WriteJson(w http.ResponseWriter, httpcode int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(httpcode)
	if err := json.NewEncoder(w).Encode(data); err != nil { //пишем в ответ http
		log.Printf("write json: %v", err)
	}
}
