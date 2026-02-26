package api

import (
	"net/http"

	"TODO-list/internal/api/handlers"
)

func NewRouter() http.Handler {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./web"))
	mux.Handle("/", fileServer)

	mux.HandleFunc("/api/nextdate", handlers.NextDateHandler)
	mux.HandleFunc("/api/task", handlers.TaskHandler)
	mux.HandleFunc("/api/tasks", handlers.TasksHandler)
	mux.HandleFunc("/api/task/done", handlers.DoneHandler)

	return mux
}
