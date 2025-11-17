package inmemory

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	TaskDomain "hwproject/internal/domain/tasks/models"
	UserDomain "hwproject/internal/domain/users/models"
)

type Storage struct {
	tasks    map[string]TaskDomain.Task
	users    map[string]UserDomain.User
	mu       sync.RWMutex
	filePath string
}

// NewInmemoryStorage создает хранилище и загружает данные из файла
func NewInmemoryStorage(filePath string) *Storage { // ← ДОБАВИЛИ ПАРАМЕТР
	storage := &Storage{
		tasks:    make(map[string]TaskDomain.Task),
		users:    make(map[string]UserDomain.User),
		filePath: filePath, // ← СОХРАНЯЕМ ПУТЬ
	}

	// Загружаем данные при создании
	if err := storage.loadFromFile(); err != nil {
		fmt.Printf("Warning: could not load data from file: %v\n", err)
	}

	return storage
}

// loadFromFile загружает данные из JSON файла
func (s *Storage) loadFromFile() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.Open(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Файла нет - это нормально при первом запуске
			return nil
		}
		return err
	}
	defer file.Close()

	var data struct {
		Users map[string]UserDomain.User `json:"users"`
		Tasks map[string]TaskDomain.Task `json:"tasks"`
	}

	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&data); err != nil {
		return err
	}

	// Восстанавливаем данные
	if data.Users != nil {
		s.users = data.Users
	}
	if data.Tasks != nil {
		s.tasks = data.Tasks
	}

	fmt.Printf("Loaded %d users and %d tasks from %s\n", len(s.users), len(s.tasks), s.filePath)
	return nil
}

// saveToFile сохраняет данные в JSON файл
func (s *Storage) saveToFile() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data := struct {
		Users map[string]UserDomain.User `json:"users"`
		Tasks map[string]TaskDomain.Task `json:"tasks"`
	}{
		Users: s.users,
		Tasks: s.tasks,
	}

	file, err := os.Create(s.filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(data); err != nil {
		return err
	}

	fmt.Printf("Saved %d users and %d tasks to %s\n", len(s.users), len(s.tasks), s.filePath)
	return nil
}

func (s *Storage) asyncSave() {
	go func() {
		if err := s.saveToFile(); err != nil {
			fmt.Printf("Failed to save to file: %v\n", err)
		}
	}()
}

// SyncToDatabase переносит данные из in-memory в базу данных
func (s *Storage) SyncToDatabase(dbStorage interface{}) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	db, ok := dbStorage.(interface {
		GetUser(userUID string) (UserDomain.User, error)
		CreateUser(user UserDomain.User) (UserDomain.User, error)
		GetTask(taskID string, userUID string) (TaskDomain.Task, error)
		CreateTask(task TaskDomain.Task, userUID string) (TaskDomain.Task, error)
	})
	if !ok {
		return fmt.Errorf("invalid database storage type")
	}

	fmt.Printf("Syncing %d users and %d tasks to database...\n", len(s.users), len(s.tasks))

	// Синхронизируем пользователей
	for _, user := range s.users {
		_, err := db.GetUser(user.UID)
		if err != nil {
			// Пользователя нет - создаем
			if _, err := db.CreateUser(user); err != nil {
				fmt.Printf("Failed to sync user %s: %v\n", user.UID, err)
			} else {
				fmt.Printf("Synced user: %s\n", user.Email)
			}
		}
	}

	// Синхронизируем задачи
	for _, task := range s.tasks {
		_, err := db.GetTask(task.ID, task.UserUID)
		if err != nil {
			// Задачи нет - создаем
			if _, err := db.CreateTask(task, task.UserUID); err != nil {
				fmt.Printf("Failed to sync task %s: %v\n", task.ID, err)
			} else {
				fmt.Printf("Synced task: %s\n", task.Title)
			}
		}
	}

	fmt.Println("Data sync completed!")
	return nil
}
