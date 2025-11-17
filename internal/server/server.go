package server

import (
	"fmt"
	"hwproject/internal"
	TaskDomain "hwproject/internal/domain/tasks/models"
	UserDomain "hwproject/internal/domain/users/models"
	"hwproject/internal/server/auth"
	"hwproject/internal/server/middleware"
	"net/http"
	"time"
)

type StorageInterface interface {
	TaskStorage
	UserStorage
}

type TaskStorage interface {
	CreateTask(task TaskDomain.Task, userUID string) (TaskDomain.Task, error)
	GetTasks(userUID string) (map[string]TaskDomain.Task, error)
	GetTask(taskID string, userUID string) (TaskDomain.Task, error)
	UpdateTask(task TaskDomain.Task, userUID string) (TaskDomain.Task, error)
	DeleteTask(taskID string, userUID string) (TaskDomain.Task, error)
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

	router.HandleFunc("/tasks", middleware.AuthMiddleware(api.jwtSigner)(api.GetTasks))
	router.HandleFunc("/tasks/", middleware.AuthMiddleware(api.jwtSigner)(api.GetTask))
	router.HandleFunc("/tasks/create", middleware.AuthMiddleware(api.jwtSigner)(api.CreateTask))
	router.HandleFunc("/tasks/update/", middleware.AuthMiddleware(api.jwtSigner)(api.UpdateTask))
	router.HandleFunc("/tasks/delete/", middleware.AuthMiddleware(api.jwtSigner)(api.DeleteTask))

	router.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		api.GetUsers(w, r)
	})

	router.HandleFunc("/users/{uid}", func(w http.ResponseWriter, r *http.Request) { // ← ИЗМЕНИЛ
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

	router.HandleFunc("/users/update/{uid}", func(w http.ResponseWriter, r *http.Request) { // ← ИЗМЕНИЛ
		if r.Method != http.MethodPut {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		api.UpdateUser(w, r)
	})

	router.HandleFunc("/users/delete/{uid}", func(w http.ResponseWriter, r *http.Request) { // ← ИЗМЕНИЛ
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

	router.HandleFunc("/users/profile", middleware.AuthMiddleware(api.jwtSigner)(api.ProfileUser))

	router.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Write([]byte("service is working correctly"))
	})

	api.srv.Handler = router

}
