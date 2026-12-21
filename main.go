package main

import (
	"go_final_project/pkg/api"
	_ "go_final_project/pkg/dateutils"
	"go_final_project/pkg/db"
	"log"
	"net/http"
	"os"
)

const webDir = "./web"

func main() {
	// 1. Инициализация БД
	if err := db.Init("scheduler.db"); err != nil {
		panic(err)
	}

	// 2. Получение порта из переменной окружения или значение по умолчанию
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	// 3. Регистрация API‑обработчиков
	api.Init()

	// 4. Настройка статической раздачи файлов (фронтенд)
	http.Handle("/", http.FileServer(http.Dir(webDir)))

	// 5. Запуск ОДНОГО сервера на указанном порту
	log.Println("Сервер запущен на :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
