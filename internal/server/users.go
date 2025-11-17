package server

import (
	"encoding/json"
	UserDomain "hwproject/internal/domain/users/models"
	UsersService "hwproject/internal/service/userservice"
	"net/http"
	"strings"
)

func (srv *RentAPI) GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	usersMap := srv.db.GetUsers()

	userSlice := make([]UserDomain.User, 0, len(usersMap))

	for _, user := range usersMap {
		userSlice = append(userSlice, user)
	}

	json.NewEncoder(w).Encode(userSlice)
}

func (srv *RentAPI) CreateUser(w http.ResponseWriter, r *http.Request) {
	var newUser UserDomain.User

	if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	useCase := UsersService.NewUserService(srv.db)
	createdUser, err := useCase.CreateUser(newUser)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdUser)

}

func (srv *RentAPI) GetUser(w http.ResponseWriter, r *http.Request) {
	userUID := strings.TrimPrefix(r.URL.Path, "/users/")

	user, err := srv.db.GetUser(userUID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func (srv *RentAPI) UpdateUser(w http.ResponseWriter, r *http.Request) {
	userUID := strings.TrimPrefix(r.URL.Path, "/users/update/")

	var updatedUser UserDomain.User

	if err := json.NewDecoder(r.Body).Decode(&updatedUser); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updatedUser.UID = userUID

	updatedUserPtr, err := srv.db.UpdateUser(updatedUser)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(updatedUserPtr)
}

func (srv *RentAPI) DeleteUser(w http.ResponseWriter, r *http.Request) {
	userUID := strings.TrimPrefix(r.URL.Path, "/users/delete/")

	deletedUser, err := srv.db.DeleteUser(userUID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(deletedUser)
}

func (srv *RentAPI) LoginUser(w http.ResponseWriter, r *http.Request) {
	var req UserDomain.UserRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	useCase := UsersService.NewUserService(srv.db)

	user, err := useCase.LoginUser(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	access, err := srv.jwtSigner.NewAccessToken(user.UID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}

	refresh, err := srv.jwtSigner.NewRefreshToken(user.UID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}

	// access_token в cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token", // Для middleware
		Value:    access,
		Path:     "/",
		Domain:   "localhost",
		MaxAge:   60 * 60 * 24,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})

	// Существующий refresh_token
	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refresh,
		Path:     "/",
		Domain:   "localhost",
		MaxAge:   60 * 60 * 24,
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user":   user,
		"access": access,
	})
}

func (srv *RentAPI) ProfileUser(w http.ResponseWriter, r *http.Request) {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
		return
	}

	parts := strings.Split(authHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		http.Error(w, "Invalid Authorization header format", http.StatusUnauthorized)
		return
	}

	tokenString := parts[1]

	claims, err := srv.jwtSigner.ParseToken(tokenString)
	if err != nil {
		http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
		return
	}

	user, err := srv.db.GetUser(claims.UserUID)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"user": user,
	})
}
