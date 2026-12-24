package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"go_final_project/pkg/db"
)

func taskHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		AddTaskHandler(w, r)
	case http.MethodGet:
		getTaskHandler(w, r)
	case http.MethodPut:
		updateTaskHandler(w, r)
	case http.MethodDelete:
		deleteTaskHandler(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// getTaskHandler — GET /api/task?id=<число>: возвращает задачу по id
func getTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeJson(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		log.Printf("getTaskHandler: ошибка БД: %v", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка"})
		return
	}

	writeJson(w, http.StatusOK, task)
}

// updateTaskHandler — PUT /api/task: обновляет существующую задачу
func updateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Ошибка формата JSON"})
		return
	}

	if task.ID == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор задачи"})
		return
	}

	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	// та же проверка даты и правил повторения, что при добавлении
	if err := checkDate(&task); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if err := db.UpdateTask(&task); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeJson(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		log.Printf("updateTaskHandler: ошибка БД: %v", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Ошибка обновления задачи"})
		return
	}

	// успешное обновление — пустой JSON {}
	writeJson(w, http.StatusOK, struct{}{})
}
