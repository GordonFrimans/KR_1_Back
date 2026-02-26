package users

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

type User struct {
	ID    int
	Email string
	Age   int
	Name  string
}
type ValidationError struct {
	Field   string      // какое поле ошибка
	Message string      // сообщение
	Value   interface{} // значение которое не прошло валидацию
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("validation error in field '%s': %s (value: %v)", e.Field, e.Message, e.Value)
}

func ParseUser(data []byte) (*User, error) {
	reader := bytes.NewReader(data)
	user := &User{}
	if err := json.NewDecoder(reader).Decode(user); err != nil {
		return nil, err // парсинг упал
	}

	// Валидируем ТУТ ЖЕ
	if err := validateUser(user); err != nil {
		return nil, err
	}

	return user, nil
}

func ValidateUsers(users []*User) map[int]error {
	mapError := make(map[int]error)
	for i, user := range users {
		if err := validateUser(user); err != nil {
			mapError[i] = err
		}
	}
	return mapError
}

func validateUser(user *User) error {
	if user.Age < 18 || user.Age > 120 {
		return &ValidationError{
			Field:   "age",
			Message: "Incorrect age",
			Value:   user.Age,
		}
	}
	if !strings.Contains(user.Email, "@") {
		return &ValidationError{
			Field:   "email",
			Message: "must contain @",
			Value:   user.Email,
		}
	}
	return nil
}
