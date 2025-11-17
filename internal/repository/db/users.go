package db

import (
	"context"
	"errors"
	"fmt"
	UserDomain "hwproject/internal/domain/users/models"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type userStorage struct {
	db *pgx.Conn
}

func (us *userStorage) GetUser(UserUID string) (UserDomain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user UserDomain.User

	row := us.db.QueryRow(ctx, "SELECT uid, name, email, password FROM users WHERE uid = $1", UserUID)

	err := row.Scan(&user.UID, &user.Name, &user.Email, &user.Password)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserDomain.User{}, fmt.Errorf("user not found")
		}
		return UserDomain.User{}, err
	}

	return user, nil
}

func (us *userStorage) GetUsers() map[string]UserDomain.User {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := us.db.Query(ctx, "SELECT uid, name, email, password FROM users")
	if err != nil {
		return map[string]UserDomain.User{}
	}

	users := make(map[string]UserDomain.User)
	for rows.Next() {
		var user UserDomain.User
		if err := rows.Scan(&user.UID, &user.Name, &user.Email, &user.Password); err != nil {
			continue
		}
		users[user.UID] = user
	}

	return users
}

func (us *userStorage) CreateUser(user UserDomain.User) (UserDomain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if user.UID == "" {
		user.UID = uuid.New().String()
	}

	var createdUser UserDomain.User
	err := us.db.QueryRow(
		ctx,
		"INSERT INTO users(uid, name, email, password) VALUES($1, $2, $3, $4) RETURNING uid, name, email, password",
		user.UID, user.Name, user.Email, user.Password,
	).Scan(&createdUser.UID, &createdUser.Name, &createdUser.Email, &createdUser.Password)

	if err != nil {
		return UserDomain.User{}, err
	}

	return createdUser, nil
}

func (us *userStorage) UpdateUser(user UserDomain.User) (UserDomain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var updatedUser UserDomain.User
	err := us.db.QueryRow(
		ctx,
		"UPDATE users SET name = $1, email = $2, password = $3 WHERE uid = $4 RETURNING uid, name, email, password",
		user.Name, user.Email, user.Password, user.UID,
	).Scan(&updatedUser.UID, &updatedUser.Name, &updatedUser.Email, &updatedUser.Password)

	if err != nil {
		return UserDomain.User{}, err
	}

	return updatedUser, nil
}

func (us *userStorage) DeleteUser(userUID string) (UserDomain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := us.GetUser(userUID)
	if err != nil {
		return UserDomain.User{}, err
	}

	_, err = us.db.Exec(ctx, "DELETE FROM users WHERE uid = $1", userUID)
	if err != nil {
		return UserDomain.User{}, err
	}

	return user, nil
}

func (us *userStorage) GetUserForAuth(user UserDomain.UserRequest) (UserDomain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var authUser UserDomain.User

	row := us.db.QueryRow(ctx, "SELECT uid, name, email, password FROM users WHERE email = $1", user.Email)

	err := row.Scan(&authUser.UID, &authUser.Name, &authUser.Email, &authUser.Password)

	if err != nil {
		return UserDomain.User{}, err
	}

	return authUser, nil
}
