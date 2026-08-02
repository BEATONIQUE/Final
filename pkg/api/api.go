package api

import "github.com/go-chi/chi/v5"

func Init(router *chi.Mux) {

	router.Get("/api/nextdate", nextDateHandler)

	router.Get("/api/tasks", tasksHandler)
	router.Post("/api/tasks", searchTaskHandler)

	router.Get("/api/task", getTaskHandler)
	router.Post("/api/task", addTaskHandler)
	router.Put("/api/task", updateTaskHandler)
	router.Delete("/api/task", deleteTaskHandler)
	router.Post("/api/task/done", completeTaskHandler)
}
