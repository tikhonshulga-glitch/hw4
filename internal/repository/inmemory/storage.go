package inmemory

import (
	TaskDomain "hwproject/internal/domain/tasks/models"
	UserDomain "hwproject/internal/domain/users/models"
)

// var Tasks []TasksInMemory.Task

// var Users []UsersInMemory.User

type Storage struct {
	tasks map[string]TaskDomain.Task
	users map[string]UserDomain.User
}

func NewInmemoryStorage() *Storage {
	return &Storage{
		tasks: make(map[string]TaskDomain.Task),
		users: make(map[string]UserDomain.User),
	}
}
