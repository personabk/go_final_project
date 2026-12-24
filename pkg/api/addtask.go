package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"go_final_project/pkg/dateutils"
	"go_final_project/pkg/db"
)

const layout = "20060102"

// writeJson устанавливает заголовок и сериализует данные в JSON
func writeJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// AddTaskHandler — логика добавления задачи
func AddTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Ошибка формата JSON"})
		return
	}

	if task.Title == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "Не указан заголовок задачи"})
		return
	}

	if err := checkDate(&task); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	// Сохраняем в БД
	id, err := db.AddTask(&task)
	if err != nil {
		log.Printf("Ошибка БД: %v", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Ошибка сохранения задачи"})
		return
	}

	writeJson(w, http.StatusOK, map[string]int64{"id": id})
}

func checkDate(task *db.Task) error {
	now := time.Now()
	today := now.Format(layout)

	if task.Date == "" {
		task.Date = today
	}

	if _, err := time.Parse(layout, task.Date); err != nil {
		return errors.New("неверный формат даты")
	}

	if task.Repeat != "" {
		next, err := dateutils.NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return err
		}
		if task.Date < today {
			task.Date = next
		}
	} else if task.Date < today {
		task.Date = today
	}

	return nil
}
