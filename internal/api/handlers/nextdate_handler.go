package handlers

import (
	"net/http"
	"time"

	"TODO-list/internal/service"
)

func NextDateHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.URL.Query().Get("now")
	date := r.URL.Query().Get("date")
	repeat := r.URL.Query().Get("repeat")

	var now time.Time
	var err error
	if nowStr == "" {
		now = time.Now()
	} else {
		now, err = time.Parse("20060102", nowStr)
		if err != nil {
			http.Error(w, "Неверный формат параметра now", http.StatusBadRequest)
			return
		}
	}

	if date == "" {
		http.Error(w, "Не указан параметр date", http.StatusBadRequest)
		return
	}
	if repeat == "" {
		http.Error(w, "Не указан параметр repeat", http.StatusBadRequest)
		return
	}

	nextDate, err := service.NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain")
	w.Write([]byte(nextDate))
}
