package handlers

import (
	"net/http"

	"TODO-list/internal/storage"
	"TODO-list/internal/storage/models"
)

type TasksResponse struct {
	Tasks []*models.Task `json:"tasks"`
}

func TasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := storage.GetTasks(50)
	if err != nil {
		writeError(w, "Ошибка получения задач: "+err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, TasksResponse{Tasks: tasks}, http.StatusOK)
}
