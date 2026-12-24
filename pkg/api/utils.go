package api

import (
	"encoding/json"
	"net/http"
)

func WriteJson(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json; charset=UTF-8") // Устанавливаем заголовок — чтобы браузер понял, что ответ в JSON
	encoder := json.NewEncoder(w)
	encoder.Encode(data)
}
