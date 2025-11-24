package server

import (
	"encoding/json"
	TaskDomain "hwproject/internal/domain/tasks/models"
	"net/http"
	"strings"
)

func (srv *RentAPI) GetTasks(w http.ResponseWriter, r *http.Request) {
	// ИЗВЛЕКАЕМ userUID из контекста (из middleware)
	userUID, ok := r.Context().Value("userUID").(string)
	if !ok {
		http.Error(w, "User UID not found", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	tasksMap, err := srv.db.GetTasks(userUID) // ПЕРЕДАЕМ userUID
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	taskSlice := make([]TaskDomain.Task, 0, len(tasksMap))
	for _, task := range tasksMap {
		taskSlice = append(taskSlice, task)
	}

	json.NewEncoder(w).Encode(taskSlice)
}

func (srv *RentAPI) CreateTask(w http.ResponseWriter, r *http.Request) {
	// ИЗВЛЕКАЕМ userUID из контекста
	userUID, ok := r.Context().Value("userUID").(string)
	if !ok {
		http.Error(w, "User UID not found", http.StatusUnauthorized)
		return
	}

	var newTask TaskDomain.Task
	if err := json.NewDecoder(r.Body).Decode(&newTask); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	createdTask, err := srv.db.CreateTask(newTask, userUID) // ПЕРЕДАЕМ userUID
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdTask)
}

func (srv *RentAPI) GetTask(w http.ResponseWriter, r *http.Request) {
	// ИЗВЛЕКАЕМ userUID из контекста
	userUID, ok := r.Context().Value("userUID").(string)
	if !ok {
		http.Error(w, "User UID not found", http.StatusUnauthorized)
		return
	}

	taskID := strings.TrimPrefix(r.URL.Path, "/tasks/")
	// УБИРАЕМ конвертацию в число - ID теперь строка

	task, err := srv.db.GetTask(taskID, userUID) // ПЕРЕДАЕМ userUID
	if err != nil {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

func (srv *RentAPI) UpdateTask(w http.ResponseWriter, r *http.Request) {
	// ИЗВЛЕКАЕМ userUID из контекста
	userUID, ok := r.Context().Value("userUID").(string)
	if !ok {
		http.Error(w, "User UID not found", http.StatusUnauthorized)
		return
	}

	taskID := strings.TrimPrefix(r.URL.Path, "/tasks/update/")
	// УБИРАЕМ конвертацию в число

	var updatedTask TaskDomain.Task
	if err := json.NewDecoder(r.Body).Decode(&updatedTask); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	updatedTask.ID = taskID

	updatedTaskPtr, err := srv.db.UpdateTask(updatedTask, userUID) // ПЕРЕДАЕМ userUID
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedTaskPtr)
}

func (srv *RentAPI) DeleteTask(w http.ResponseWriter, r *http.Request) {
	// ИЗВЛЕКАЕМ userUID из контекста
	userUID, ok := r.Context().Value("userUID").(string)
	if !ok {
		http.Error(w, "User UID not found", http.StatusUnauthorized)
		return
	}

	taskID := strings.TrimPrefix(r.URL.Path, "/tasks/delete/")
	// УБИРАЕМ конвертацию в число

	deletedTask, err := srv.db.DeleteTask(taskID, userUID) // ПЕРЕДАЕМ userUID
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(deletedTask)
}
