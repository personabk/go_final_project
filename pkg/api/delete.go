package api

import (
	"net/http"

	"go_final_project/pkg/db"
)

// deleteTaskHandler — DELETE /api/task?id=<число>: удаляет задачу
func deleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	if err := db.DeleteTask(id); err != nil {
		writeJson(w, map[string]string{"error": "Задача не найдена"})
		return
	}

	writeJson(w, struct{}{})
}
