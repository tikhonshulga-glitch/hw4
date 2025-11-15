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

func (tsk *taskStorage) GetTask(TaskID string) (TaskDomain.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var task TaskDomain.Task

	row := tsk.db.QueryRow(ctx, "SELECT id, tittle, decription, status FROM tasks WHERE id = $1", TaskID)

	err := row.Scan(&task.ID, &task.Title, &task.Description, &task.Status)

	if err != nil {
		return TaskDomain.Task{}, err
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return TaskDomain.Task{}, fmt.Errorf("task not found")
	}

	return task, nil
}

func (tsk *taskStorage) GetTasks() map[string]TaskDomain.Task {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := tsk.db.Query(ctx, "SELECT id, tittle, description, status FROM tasks")
	if err != nil {
		return map[string]TaskDomain.Task{}
	}

	tasks := make(map[string]TaskDomain.Task)
	for rows.Next() {
		var task TaskDomain.Task
		if err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.Status); err != nil {
			continue
		}
		tasks[task.ID] = task
	}

	return tasks
}

func (tsk *taskStorage) CreateTask(task TaskDomain.Task) (TaskDomain.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := tsk.db.Exec(ctx, "INSERT INTO tasks(tittle, description, status) VALUES($1, $2, $3)",
		task.Title, task.Description, task.Status)
	if err != nil {
		return TaskDomain.Task{}, err
	}

	return task, nil
}

func (tsk *taskStorage) UpdateTask(task TaskDomain.Task) (TaskDomain.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := tsk.db.Exec(ctx, "UPDATE tasks SET tittle = $1, description = $2, status = $3 WHERE id = $4",
		task.Title, task.Description, task.Status, task.ID)
	if err != nil {
		return TaskDomain.Task{}, err
	}

	return task, nil
}

func (tsk *taskStorage) DeleteTask(taskID string) (TaskDomain.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var task TaskDomain.Task

	err := tsk.db.QueryRow(ctx, "SELECT id, title, description, status FROM tasks WHERE id = $1", taskID).
		Scan(&task.ID, &task.Title, &task.Description, &task.Status)
	if err != nil {
		return TaskDomain.Task{}, err
	}

	_, err = tsk.db.Exec(ctx, "DELETE FROM tasks WHERE id = $1", taskID)
	if err != nil {
		return TaskDomain.Task{}, err
	}

	return task, nil
}
