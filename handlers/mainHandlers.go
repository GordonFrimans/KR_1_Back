package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	dbjson "main/dbJson"
	"main/logger"
	"main/users"
)

type UserHandler struct {
	Store  *dbjson.UsersStorage
	logger logger.Logger
}

func NewUserHandler(store *dbjson.UsersStorage, logger logger.Logger) *UserHandler {
	return &UserHandler{
		Store:  store,
		logger: logger,
	}
}

// POST /users
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	// 1. Читаем тело запроса, так как ParseUser требует []byte
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusInternalServerError)
		return
	}
	defer r.Body.Close()

	// 2. Вызываем вашу функцию парсинга и валидации
	user, err := users.ParseUser(body)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")

		// 3. Проверяем, является ли ошибка кастомной ошибкой валидации
		if vErr, ok := err.(*users.ValidationError); ok {
			w.WriteHeader(http.StatusBadRequest) // Или http.StatusUnprocessableEntity (422)
			// Возвращаем красивый JSON с деталями ошибки
			json.NewEncoder(w).Encode(map[string]interface{}{
				"error":   "Validation error",
				"field":   vErr.Field,
				"message": vErr.Message,
				"value":   vErr.Value,
			})
			return
		}

		// Если это просто битый JSON
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid JSON format",
		})
		return
	}

	// 4. (Эмуляция) Здесь должен быть вызов к БД для сохранения
	// repo.Save(user)

	id := h.Store.AddUser(*user)
	h.logger.Log("INFO", fmt.Sprintf("Создан user с id=%v", id))

	// 5. Возвращаем успешный ответ
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
}

// GET на получение юзер /users/:id
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// Можно сразу конвертировать в int, если нужно
	userID, err := strconv.Atoi(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid User ID",
		})
		h.logger.Log("ERR", "Invalid User ID")
		return
	}
	w.Header().Set("Content-Type", "application/json")

	user, err := h.Store.GetUserByID(userID)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": fmt.Sprintf("ERR = %v", err),
		})
		h.logger.Log("ERR", fmt.Sprintf("ERR = %v", err))
		return
	}
	h.logger.Log("INFO", fmt.Sprintf("Get User id=%v", userID))
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(user)
}

func (h *UserHandler) DefaultHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	h.logger.Log("INFO", "default")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Добро пожаловать в моё приложение FastAPI!",
	})
}

// GET /users +pagination
func (h *UserHandler) GetUsers(w http.ResponseWriter, r *http.Request) {
	users := h.Store.GetUsers()
	if len(users) == 0 {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "No users found",
		})
		h.logger.Log("ERR", "No users found")

	}
	h.logger.Log("INFO", "Get all users")
	json.NewEncoder(w).Encode(users)
}

// DELETE /users/:id
// DeleteUserByID
func (h *UserHandler) DeleteUserByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// Можно сразу конвертировать в int, если нужно
	userID, err := strconv.Atoi(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Invalid User ID",
		})
		h.logger.Log("ERR", "Invalid User ID")
		return
	}
	h.Store.DeleteUserByID(userID)
	h.logger.Log("INFO", fmt.Sprintf("User id=%v Del", userID))
	w.WriteHeader(http.StatusOK)
}

type Feedback struct {
	Name    string `json:"name"`
	Message string `json:"message"`
}

var feedbacks []Feedback

func (h *UserHandler) FeedBackHandler(w http.ResponseWriter, r *http.Request) {
	// Только POST запросы
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var fb Feedback
	// Декодируем входящий JSON
	if err := json.NewDecoder(r.Body).Decode(&fb); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Слайс для сбора ошибок валидации (имитация ответа Pydantic)
	var validationErrors []map[string]interface{}

	// Валидация поля name (от 2 до 50 символов)
	// Используем utf8.RuneCountInString для корректного подсчета русских букв
	nameLen := utf8.RuneCountInString(fb.Name)
	if nameLen < 2 || nameLen > 50 {
		validationErrors = append(validationErrors, map[string]interface{}{
			"type":  "string_too_short",
			"loc":   []string{"body", "name"},
			"msg":   "String should have at least 2 characters (and max 50)",
			"input": fb.Name,
		})
	}

	// Валидация поля message (от 10 до 500 символов)
	msgLen := utf8.RuneCountInString(fb.Message)
	if msgLen < 10 || msgLen > 500 {
		validationErrors = append(validationErrors, map[string]interface{}{
			"type":  "string_too_short",
			"loc":   []string{"body", "message"},
			"msg":   "String should have at least 10 characters (and max 500)",
			"input": fb.Message,
		})
	}

	// Кастомная валидация на запрещенные слова (любой регистр и падеж)
	lowerMsg := strings.ToLower(fb.Message)
	forbiddenWords := []string{"кринж", "рофл", "вайб"}
	hasForbidden := false

	for _, word := range forbiddenWords {
		// Простая проверка на вхождение подстроки (покроет большинство падежей для этих корней)
		if strings.Contains(lowerMsg, word) {
			hasForbidden = true
			break
		}
	}

	if hasForbidden {
		validationErrors = append(validationErrors, map[string]interface{}{
			"type":  "value_error",
			"loc":   []string{"body", "message"},
			"msg":   "Value error, Использование недопустимых слов",
			"input": fb.Message,
		})
	}

	// Если есть ошибки валидации, возвращаем статус 422 и структуру ошибок
	if len(validationErrors) > 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity) // 422 HTTP Code
		json.NewEncoder(w).Encode(map[string]interface{}{
			"detail": validationErrors,
		})
		return
	}

	// Сохраняем отзыв в хранилище
	feedbacks = append(feedbacks, fb)

	// Формируем успешный ответ
	responseMsg := fmt.Sprintf("Спасибо, %s! Ваш отзыв сохранён.", fb.Name)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": responseMsg,
	})
}

type CalculateRequest struct {
	Num1 float64 `json:"num1"`
	Num2 float64 `json:"num2"`
}

func (h *UserHandler) CalculateHandler(w http.ResponseWriter, r *http.Request) {
	// Разрешаем только POST-запросы
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CalculateRequest
	// Парсим входящий JSON с числами
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Считаем сумму
	sum := req.Num1 + req.Num2

	// Формируем успешный ответ
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// Возвращаем результат в формате {"result": 15}
	json.NewEncoder(w).Encode(map[string]float64{
		"result": sum,
	})
}

func (h *UserHandler) ServerFile(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(`<!DOCTYPE html>
	<html lang="ru">
	<head>
	<meta charset="UTF-8">
	<title> Пример простой страницы html</title>
	</head>
	<body>
	Я ОБОЖАЮ ВСТАВАТЬ К ПЕРВОЙ ПАРЕ :)
	</body>
	</html>`))
}
