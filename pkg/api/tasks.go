package api

import (
	"log"
	"net/http"

	"go_final_project/pkg/db"
)

type TasksResp struct {
	Tasks []*db.Task `json:"tasks"`
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	tasks, err := db.Tasks(50)
	if err != nil {
		log.Printf("Ошибка получения задач: %v", err)
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "Ошибка получения задач"})
		return
	}

	writeJson(w, http.StatusOK, TasksResp{Tasks: tasks})
}
