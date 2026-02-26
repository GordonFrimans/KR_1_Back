package dbjson

import (
	"errors"
	"sync"

	"main/users"
)

type UsersStorage struct {
	// Используем map для быстрого доступа по ID (O(1))
	data   map[int]users.User
	lastID int // Чтобы генерировать ID (автоинкремент)
	mu     sync.RWMutex
}

func NewUsersStorage() *UsersStorage {
	return &UsersStorage{
		data: make(map[int]users.User),
	}
}

// AddUser теперь возвращает ID созданного юзера или самого юзера с ID
func (s *UsersStorage) AddUser(user users.User) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.lastID++         // Генерируем новый ID
	user.ID = s.lastID // Присваиваем его пользователю
	s.data[user.ID] = user

	return user.ID
}

func (s *UsersStorage) GetUserByID(id int) (users.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.data[id]
	if !exists {
		return users.User{}, errors.New("Пользователь с таким ID не найден!")
	}
	return user, nil
}

func (s *UsersStorage) GetUsers() []users.User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	users := make([]users.User, 0, 0)
	for _, v := range s.data {
		users = append(users, v)
	}
	return users
}

func (s *UsersStorage) DeleteUserByID(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, id)
}
