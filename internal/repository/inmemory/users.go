package inmemory

import (
	"fmt"
	UserDomain "hwproject/internal/domain/users/models"

	"github.com/google/uuid"
)

func (s *Storage) GetUsers() map[string]UserDomain.User {
	return s.users
}

func (s *Storage) CreateUser(user UserDomain.User) (UserDomain.User, error) {
	// Проверка уникальности email
	for _, u := range s.users {
		if u.Email == user.Email {
			return UserDomain.User{}, fmt.Errorf("user with this email %s already registered", user.Email)
		}
	}

	// Генерация UID
	user.UID = uuid.New().String()

	s.users[user.UID] = user
	s.asyncSave()
	return user, nil
}

func (s *Storage) GetUser(userUID string) (UserDomain.User, error) {
	user, exists := s.users[userUID]

	if !exists {
		return UserDomain.User{}, fmt.Errorf("user with UID %s not found", userUID)
	}

	return user, nil
}

func (s *Storage) UpdateUser(user UserDomain.User) (UserDomain.User, error) {
	_, exists := s.users[user.UID]

	if !exists {
		return UserDomain.User{}, fmt.Errorf("user with UID %s not found", user.UID)
	}

	s.users[user.UID] = user
	s.asyncSave()
	return user, nil

}

func (s *Storage) DeleteUser(userUID string) (UserDomain.User, error) {
	user, exists := s.users[userUID]

	if !exists {
		return UserDomain.User{}, fmt.Errorf("user with UID %s not found", userUID)
	}

	delete(s.users, userUID)
	s.asyncSave()
	return user, nil
}

func (s *Storage) GetUserForAuth(user UserDomain.UserRequest) (UserDomain.User, error) {
	for _, u := range s.users {
		if u.Email == user.Email {
			return u, nil
		}
	}
	return UserDomain.User{}, fmt.Errorf("user has not been registered")
}
