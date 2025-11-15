package inmemory

import (
	"fmt"
	TaskDomain "hwproject/internal/domain/tasks/models"
	"strconv"
)

func (s *Storage) GetTasks() map[string]TaskDomain.Task {
	return s.tasks
}

func (s *Storage) CreateTask(task TaskDomain.Task) (TaskDomain.Task, error) {

	if task.Status != "new" && task.Status != "in process" && task.Status != "done" {
		return TaskDomain.Task{}, fmt.Errorf("task with ID %s has incorrect status", task.ID)
	}

	maxID := 0
	for idStr := range s.tasks {
		idInt, err := strconv.Atoi(idStr)
		if err != nil {
			continue
		}
		if idInt > maxID {
			maxID = idInt
		}
	}

	newID := maxID + 1
	task.ID = strconv.Itoa(newID)

	s.tasks[task.ID] = task

	return task, nil
}

func (s *Storage) GetTask(taskID string) (TaskDomain.Task, error) {
	task, exists := s.tasks[taskID]

	if !exists {
		return TaskDomain.Task{}, fmt.Errorf("task with ID %s not found", taskID)
	}

	return task, nil
}

func (s *Storage) UpdateTask(task TaskDomain.Task) (TaskDomain.Task, error) {
	_, exists := s.tasks[task.ID]
	if !exists {
		return TaskDomain.Task{}, fmt.Errorf("task with ID %s not found", task.ID)
	}

	if task.Status != "new" && task.Status != "in process" && task.Status != "done" {
		return TaskDomain.Task{}, fmt.Errorf("task with ID %s has incorrect status", task.ID)
	}

	s.tasks[task.ID] = task
	return task, nil
}

func (s *Storage) DeleteTask(taskID string) (TaskDomain.Task, error) {
	task, exists := s.tasks[taskID]

	if !exists {
		return TaskDomain.Task{}, fmt.Errorf("task with ID %s has incorrect status", taskID)
	}

	delete(s.tasks, taskID)

	return task, nil
}
