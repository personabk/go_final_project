package api

import (
	"net/http"
	"time"

	"go_final_project/pkg/dateutils"
	"go_final_project/pkg/db"
)

// doneHandler — POST /api/task/done?id=<число>: отмечает задачу выполненной.
// Периодическая задача переносится на следующую дату, одноразовая — удаляется.
func doneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if id == "" {
		writeJson(w, map[string]string{"error": "Не указан идентификатор"})
		return
	}

	task, err := db.GetTask(id)
	if err != nil {
		writeJson(w, map[string]string{"error": "Задача не найдена"})
		return
	}

	// одноразовая задача — просто удаляем
	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
		writeJson(w, struct{}{})
		return
	}

	// у периодической считаем следующую дату:
	// если задача ещё в будущем — от её даты, иначе от текущего дня
	now := time.Now()
	var next string

	if start, err := time.Parse("20060102", task.Date); err == nil && start.After(now) {
		if next, err = dateutils.NextDate(start, task.Date, task.Repeat); err != nil {
			writeJson(w, map[string]string{"error": err.Error()})
			return
		}
	} else if next, err = dateutils.NextDate(now, task.Date, task.Repeat); err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	if err := db.UpdateDate(next, id); err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, struct{}{})
}
