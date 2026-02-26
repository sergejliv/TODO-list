package handlers

import (
	"net/http"
	"time"

	"TODO-list/internal/service"
	"TODO-list/internal/storage"
)

func DoneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeError(w, "Не указан идентификатор задачи", http.StatusBadRequest)
		return
	}

	task, err := storage.GetTask(id)
	if err != nil {
		writeError(w, err.Error(), http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		err = storage.DeleteTask(id)
		if err != nil {
			writeError(w, "Ошибка удаления задачи: "+err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, map[string]interface{}{}, http.StatusOK)
		return
	}

	now := time.Now()
	nextDate, err := service.NextDate(now, task.Date, task.Repeat)
	if err != nil {
		writeError(w, "Ошибка вычисления следующей даты: "+err.Error(), http.StatusInternalServerError)
		return
	}

	err = storage.UpdateTaskDate(id, nextDate)
	if err != nil {
		writeError(w, "Ошибка обновления даты задачи: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]interface{}{}, http.StatusOK)
}
