package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5/middleware"
)

// ErrorResponse — унифицированная структура ошибки (лучше вынести в pkg/api или models)
type ErrorResponse struct {
	Status    int    `json:"status"`
	Error     string `json:"error"`
	Path      string `json:"path"`
	RequestID string `json:"request_id,omitempty"`
}

func NotFoundHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Устанавливаем заголовок Content-Type *до* записи статуса
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// 2. Устанавливаем код 404
	w.WriteHeader(http.StatusNotFound)

	// 3. Формируем ответ, доставая RequestID из контекста chi
	resp := ErrorResponse{
		Status:    http.StatusNotFound,
		Error:     "Resource not found",
		Path:      r.URL.Path,
		RequestID: middleware.GetReqID(r.Context()),
	}

	// 4. Кодируем в JSON
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		// Fallback, если JSON не записался (редкий кейс)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
