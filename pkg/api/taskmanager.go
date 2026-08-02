package api

import (
	"net/http"
	"strconv"
	"time"

	"final-project-tdp/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := db.Tasks(50)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusInternalServerError)
		return
	}

	if tasks == nil {
		tasks = make([]*db.Task, 0)
	}

	writeToJSON(w, TasksResp{Tasks: tasks}, http.StatusOK)
}

func getTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")
	if id == "" {
		sendErrorToJSON(w, "не удалось получить идентификатор задачи", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusNotFound)
		return
	}

	writeToJSON(w, task, http.StatusOK)
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
	task, err := readFromJSON(r)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = validateTask(&task, true)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	id, err := db.AddTask(&task)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeToJSON(w, map[string]string{"id": strconv.FormatInt(id, 10)}, http.StatusCreated)
}

func updateTaskHandler(w http.ResponseWriter, r *http.Request) {

	task, err := readFromJSON(r)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = validateTask(&task, false)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusBadRequest)
		return
	}

	err = db.UpdateTask(&task)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeToJSON(w, map[string]any{}, http.StatusOK)
}

func completeTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")
	if id == "" {
		sendErrorToJSON(w, "не удалось получить идентификатор задачи", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusNotFound)
		return
	}

	if task.Repeat == "" {
		err := db.DeleteTask(task)
		if err != nil {
			sendErrorToJSON(w, err.Error(), http.StatusInternalServerError)
			return
		}
	} else {
		next, err := NextDate(time.Now(), task.Date, task.Repeat)
		if err != nil {
			sendErrorToJSON(w, err.Error(), http.StatusInternalServerError)
			return
		}

		err = db.UpdateDate(task, next)
		if err != nil {
			sendErrorToJSON(w, err.Error(), http.StatusInternalServerError)
			return

		}
	}
	writeToJSON(w, map[string]any{}, http.StatusOK)
}

func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {

	id := r.URL.Query().Get("id")
	if id == "" {
		sendErrorToJSON(w, "не удалось получить идентификатор задачи", http.StatusBadRequest)
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusNotFound)
		return
	}

	err = db.DeleteTask(task)
	if err != nil {
		sendErrorToJSON(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeToJSON(w, map[string]any{}, http.StatusOK)
}

func searchTaskHandler(w http.ResponseWriter, r *http.Request) {

}
