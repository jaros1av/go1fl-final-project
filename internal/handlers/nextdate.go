package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/jaros1av/final-project/internal/api"
)

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowDate := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time
	var err error

	if nowDate != "" {
		now, err = time.Parse(api.DateFormat, nowDate)
		if err != nil {
			http.Error(w, "parse now date: "+err.Error(), http.StatusBadRequest)
			return
		}
	} else {
		now = time.Now()
	}

	resp, err := api.NextDate(now, date, repeat)

	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err = w.Write([]byte(resp))

	if err != nil {
		log.Printf("failed to write response: %v", err)
	}
}
