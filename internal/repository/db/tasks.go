package db

import (
	"context"
	"errors"
	"fmt"
	TaskDomain "hwproject/internal/domain/tasks/models"
	"time"

	"github.com/jackc/pgx/v5"
)

type taskStorage struct {
	db *pgx.Conn
}

// GetTask - получаем задачу по ID, но проверяем что она принадлежит пользователю
func (tsk *taskStorage) GetTask(taskID string, userUID string) (TaskDomain.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var task TaskDomain.Task

	row := tsk.db.QueryRow(ctx, "SELECT id, title, description, status, user_uid FROM tasks WHERE id = $1 AND user_uid = $2", taskID, userUID)

	err := row.Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.UserUID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TaskDomain.Task{}, fmt.Errorf("task not found")
		}
		return TaskDomain.Task{}, err
	}

	return task, nil
}

// GetTasks - получаем задачи ТОЛЬКО конкретного пользователя
func (tsk *taskStorage) GetTasks(userUID string) (map[string]TaskDomain.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// ДОБАВИЛИ: WHERE user_uid = $1
	rows, err := tsk.db.Query(ctx, "SELECT id, title, description, status, user_uid FROM tasks WHERE user_uid = $1", userUID)
	if err != nil {
		return map[string]TaskDomain.Task{}, err
	}

	tasks := make(map[string]TaskDomain.Task)
	for rows.Next() {
		var task TaskDomain.Task
		if err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.UserUID); err != nil {
			continue
		}
		tasks[task.ID] = task
	}

	return tasks, nil
}

// CreateTask - создаем задачу для конкретного пользователя
func (tsk *taskStorage) CreateTask(task TaskDomain.Task, userUID string) (TaskDomain.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// ДОБАВИЛИ: user_uid в INSERT
	var createdTask TaskDomain.Task
	err := tsk.db.QueryRow(
		ctx,
		"INSERT INTO tasks(title, description, status, user_uid) VALUES($1, $2, $3, $4) RETURNING id, title, description, status, user_uid",
		task.Title, task.Description, task.Status, userUID,
	).Scan(&createdTask.ID, &createdTask.Title, &createdTask.Description, &createdTask.Status, &createdTask.UserUID)

	if err != nil {
		return TaskDomain.Task{}, err
	}

	return createdTask, nil
}

// UpdateTask - обновляем задачу, проверяя что она принадлежит пользователю
func (tsk *taskStorage) UpdateTask(task TaskDomain.Task, userUID string) (TaskDomain.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var updatedTask TaskDomain.Task
	// ДОБАВИЛИ: AND user_uid = $5 для проверки владельца
	err := tsk.db.QueryRow(
		ctx,
		"UPDATE tasks SET title = $1, description = $2, status = $3 WHERE id = $4 AND user_uid = $5 RETURNING id, title, description, status, user_uid",
		task.Title, task.Description, task.Status, task.ID, userUID,
	).Scan(&updatedTask.ID, &updatedTask.Title, &updatedTask.Description, &updatedTask.Status, &updatedTask.UserUID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TaskDomain.Task{}, fmt.Errorf("task not found or access denied")
		}
		return TaskDomain.Task{}, err
	}

	return updatedTask, nil
}

// DeleteTask - удаляем задачу, проверяя что она принадлежит пользователю
func (tsk *taskStorage) DeleteTask(taskID string, userUID string) (TaskDomain.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var task TaskDomain.Task

	// ДОБАВИЛИ: AND user_uid = $2 для проверки владельца
	err := tsk.db.QueryRow(ctx, "SELECT id, title, description, status, user_uid FROM tasks WHERE id = $1 AND user_uid = $2", taskID, userUID).
		Scan(&task.ID, &task.Title, &task.Description, &task.Status, &task.UserUID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return TaskDomain.Task{}, fmt.Errorf("task not found or access denied")
		}
		return TaskDomain.Task{}, err
	}

	// ДОБАВИЛИ: AND user_uid = $2 для безопасности
	_, err = tsk.db.Exec(ctx, "DELETE FROM tasks WHERE id = $1 AND user_uid = $2", taskID, userUID)
	if err != nil {
		return TaskDomain.Task{}, err
	}

	return task, nil
}
