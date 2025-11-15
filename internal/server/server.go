package server

import (
	"fmt"
	"hwproject/internal"
	TaskDomain "hwproject/internal/domain/tasks/models"
	UserDomain "hwproject/internal/domain/users/models"
	"hwproject/internal/server/auth"
	"net/http"
	"time"
)

type StorageInterface interface {
	TaskStorage
	UserStorage
}

type TaskStorage interface {
	GetTasks() map[string]TaskDomain.Task
	CreateTask(task TaskDomain.Task) (TaskDomain.Task, error)
	GetTask(taskID string) (TaskDomain.Task, error)
	UpdateTask(task TaskDomain.Task) (TaskDomain.Task, error)
	DeleteTask(taskID string) (TaskDomain.Task, error)
}

type UserStorage interface {
	GetUsers() map[string]UserDomain.User
	CreateUser(user UserDomain.User) (UserDomain.User, error)
	GetUser(userID string) (UserDomain.User, error)
	UpdateUser(user UserDomain.User) (UserDomain.User, error)
	DeleteUser(userID string) (UserDomain.User, error)
	GetUserForAuth(user UserDomain.UserRequest) (UserDomain.User, error)
}

type RentAPI struct {
	srv       *http.Server
	db        StorageInterface
	jwtSigner auth.HS256Signer
}

func NewServer(cfg internal.Config, db StorageInterface) *RentAPI {
	signer := auth.HS256Signer{
		Secret:     []byte("UltraH@rdSecretKey123"),
		Issuer:     "todo-service",
		Audience:   "todo-user",
		AccessTTL:  15 * time.Minute,
		RefreshTTL: 24 * 7 * time.Minute,
	}
	httpSrv := http.Server{
		Addr: fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
	}

	api := RentAPI{
		srv:       &httpSrv,
		db:        db,
		jwtSigner: signer,
	}

	api.configRouter()

	return &api

}

func (api *RentAPI) Run() error {
	return api.srv.ListenAndServe()
}

func (api *RentAPI) ShutDown() error {
	return nil
}

func (api *RentAPI) configRouter() {
	router := http.NewServeMux()

	router.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		api.GetTasks(w, r)

	})

	router.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		api.GetTask(w, r)
	})

	router.HandleFunc("/tasks/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		api.CreateTask(w, r)
	})

	router.HandleFunc("/tasks/update/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		api.UpdateTask(w, r)

	})

	router.HandleFunc("/tasks/delete/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		api.DeleteTask(w, r)
	})

	router.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		api.GetUsers(w, r)
	})

	router.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		api.GetUser(w, r)
	})

	router.HandleFunc("/users/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		api.CreateUser(w, r)
	})

	router.HandleFunc("/users/update/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		api.UpdateUser(w, r)
	})

	router.HandleFunc("/users/delete/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		api.DeleteUser(w, r)
	})

	router.HandleFunc("/users/login", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		api.LoginUser(w, r)
	})

	router.HandleFunc("/users/profile", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		api.ProfileUser(w, r)
	})

	router.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Write([]byte("service is working correctly"))
	})

	api.srv.Handler = router

}
