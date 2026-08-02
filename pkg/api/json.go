package api

import (
	"bytes"
	"encoding/json"
	"net/http"

	"final-project-tdp/pkg/db"
)

func readFromJSON(r *http.Request) (db.Task, error) {
	var task db.Task

	var buf bytes.Buffer
	_, err := buf.ReadFrom(r.Body)
	if err != nil {
		return task, err
	}
	defer r.Body.Close()

	err = json.Unmarshal(buf.Bytes(), &task)
	if err != nil {
		return task, err
	}

	return task, nil
}

func writeToJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)

	jsonData, err := json.Marshal(data)
	if err != nil {
		w.Write([]byte(`{"error":"ошибка записи ответа"}`))
		return
	}
	w.Write(jsonData)
}

func sendErrorToJSON(w http.ResponseWriter, message string, status int) {
	writeToJSON(w, map[string]string{"error": message}, status)
}
