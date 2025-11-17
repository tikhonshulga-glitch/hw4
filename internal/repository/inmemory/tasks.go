package inmemory

import (
	"fmt"
	TaskDomain "hwproject/internal/domain/tasks/models"

	"github.com/google/uuid"
)

// GetTask - получаем задачу с проверкой владельца
func (s *Storage) GetTask(taskID string, userUID string) (TaskDomain.Task, error) {
	task, exists := s.tasks[taskID]
	if !exists {
		return TaskDomain.Task{}, fmt.Errorf("task not found")
	}

	// ПРОВЕРКА что задача принадлежит пользователю
	if task.UserUID != userUID {
		return TaskDomain.Task{}, fmt.Errorf("access denied")
	}

	return task, nil
}

// GetTasks - получаем задачи ТОЛЬКО конкретного пользователя
func (s *Storage) GetTasks(userUID string) (map[string]TaskDomain.Task, error) {
	userTasks := make(map[string]TaskDomain.Task)
	for taskID, task := range s.tasks {
		// ФИЛЬТРУЕМ по пользователю
		if task.UserUID == userUID {
			userTasks[taskID] = task
		}
	}
	return userTasks, nil
}

// CreateTask - создаем задачу для конкретного пользователя
func (s *Storage) CreateTask(task TaskDomain.Task, userUID string) (TaskDomain.Task, error) {
	// Генерируем ID если не заполнен
	if task.ID == "" {
		task.ID = uuid.New().String()
	}

	// ПРИВЯЗЫВАЕМ к пользователю
	task.UserUID = userUID

	s.tasks[task.ID] = task
	s.asyncSave()
	return task, nil
}

// UpdateTask - обновляем задачу с проверкой владельца
func (s *Storage) UpdateTask(task TaskDomain.Task, userUID string) (TaskDomain.Task, error) {
	// ПРОВЕРЯЕМ что задача существует и принадлежит пользователю
	existingTask, exists := s.tasks[task.ID]
	if !exists {
		return TaskDomain.Task{}, fmt.Errorf("task not found")
	}
	if existingTask.UserUID != userUID {
		return TaskDomain.Task{}, fmt.Errorf("access denied")
	}

	// ОБНОВЛЯЕМ задачу
	task.UserUID = userUID // сохраняем привязку к пользователю
	s.tasks[task.ID] = task
	s.asyncSave()
	return task, nil
}

// DeleteTask - удаляем задачу с проверкой владельца
func (s *Storage) DeleteTask(taskID string, userUID string) (TaskDomain.Task, error) {
	// ПРОВЕРЯЕМ что задача существует и принадлежит пользователю
	task, exists := s.tasks[taskID]
	if !exists {
		return TaskDomain.Task{}, fmt.Errorf("task not found")
	}
	if task.UserUID != userUID {
		return TaskDomain.Task{}, fmt.Errorf("access denied")
	}

	// УДАЛЯЕМ задачу
	delete(s.tasks, taskID)
	s.asyncSave()
	return task, nil
}
