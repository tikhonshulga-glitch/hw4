package inmemory

import (
	"fmt"
	UserDomain "hwproject/internal/domain/users/models"
	"strconv"
)

func (s *Storage) GetUsers() map[string]UserDomain.User {
	return s.users
}

func (s *Storage) CreateUser(user UserDomain.User) (UserDomain.User, error) {

	for _, u := range s.users {
		if u.Email == user.Email {
			return UserDomain.User{}, fmt.Errorf("user with this email %s already registered", user.Email)
		}
	}

	maxID := 0
	for idStr := range s.users {
		idInt, err := strconv.Atoi(idStr)
		if err != nil {
			continue
		}
		if idInt > maxID {
			maxID = idInt
		}
	}

	newID := maxID + 1
	user.ID = strconv.Itoa(newID)

	s.users[user.ID] = user

	return user, nil

}

func (s *Storage) GetUser(userID string) (UserDomain.User, error) {
	user, exists := s.users[userID]

	if !exists {
		return UserDomain.User{}, fmt.Errorf("user with ID %s not found", userID)
	}

	return user, nil
}

func (s *Storage) UpdateUser(user UserDomain.User) (UserDomain.User, error) {
	_, exists := s.users[user.ID]

	if !exists {
		return UserDomain.User{}, fmt.Errorf("user with ID %s not found", user.ID)
	}

	s.users[user.ID] = user
	return user, nil

}

func (s *Storage) DeleteUser(userID string) (UserDomain.User, error) {
	user, exists := s.users[userID]

	if !exists {
		return UserDomain.User{}, fmt.Errorf("user with ID %s has incorrect status", userID)
	}

	delete(s.users, userID)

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
