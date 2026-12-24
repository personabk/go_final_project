package api

import (
	"errors"
	"log"
	"net/http"
	"time"

	"go_final_project/pkg/dateutils"
	"go_final_project/pkg/db"
)

// Периодическая задача переносится на следующую дату, одноразовая — удаляется.
func doneHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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
		log.Printf("doneHandler: ошибка БД: %v", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Внутренняя ошибка"})
		return
	}

	// одноразовая задача — просто удаляем
	if task.Repeat == "" {
		if err := db.DeleteTask(id); err != nil {
			log.Printf("doneHandler: ошибка удаления задачи: %v", err)
			writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Ошибка удаления задачи"})
			return
		}
		writeJson(w, http.StatusOK, struct{}{})
		return
	}

	// у периодической считаем следующую дату:
	// если задача ещё в будущем — от её даты, иначе от текущего дня
	now := time.Now()
	var next string

	if start, err := time.Parse("20060102", task.Date); err == nil && start.After(now) {
		if next, err = dateutils.NextDate(start, task.Date, task.Repeat); err != nil {
			writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
	} else if next, err = dateutils.NextDate(now, task.Date, task.Repeat); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	if err := db.UpdateDate(next, id); err != nil {
		if errors.Is(err, db.ErrNotFound) {
			writeJson(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		log.Printf("doneHandler: ошибка обновления даты: %v", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Ошибка обновления задачи"})
		return
	}

	writeJson(w, http.StatusOK, struct{}{})
}
