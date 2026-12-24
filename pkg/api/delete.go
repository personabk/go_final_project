package api

import (
	"errors"
	"log"
	"net/http"

	"go_final_project/pkg/db"
)

// deleteTaskHandler — DELETE /api/task?id=<число>: удаляет задачу
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeJson(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		log.Printf("deleteTaskHandler: ошибка БД: %v", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Ошибка удаления задачи"})
		return
	}

	writeJson(w, http.StatusOK, struct{}{})
}
