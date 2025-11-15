package db

import (
	"context"
	"errors"
	"fmt"
	UserDomain "hwproject/internal/domain/users/models"
	"time"

	"github.com/jackc/pgx/v5"
)

type userStorage struct {
	db *pgx.Conn
}

func (us *userStorage) GetUser(UserID string) (UserDomain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var user UserDomain.User

	row := us.db.QueryRow(ctx, "SELECT id, name, email, password FROM users WHERE id = $1", UserID)

	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password)

	if err != nil {
		return UserDomain.User{}, err
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return UserDomain.User{}, fmt.Errorf("user not found")
	}

	return user, nil
}

func (us *userStorage) GetUsers() map[string]UserDomain.User {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := us.db.Query(ctx, "SELECT id, name, email, password FROM users")
	if err != nil {
		return map[string]UserDomain.User{}
	}

	users := make(map[string]UserDomain.User)
	for rows.Next() {
		var user UserDomain.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email, &user.Password); err != nil {
			continue
		}
		users[user.ID] = user
	}

	return users
}

func (us *userStorage) CreateUser(user UserDomain.User) (UserDomain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := us.db.Exec(ctx, "INSERT INTO users(name, email, password) VALUES($1, $2, $3)",
		user.Name, user.Email, user.Password)
	if err != nil {
		return UserDomain.User{}, err
	}

	return user, nil
}

func (us *userStorage) UpdateUser(user UserDomain.User) (UserDomain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := us.db.Exec(ctx, "UPDATE users SET name = $1, email = $2, password = $3 WHERE id = $4",
		user.Name, user.Email, user.Password)
	if err != nil {
		return UserDomain.User{}, err
	}

	return user, nil
}

func (us *userStorage) DeleteUser(userID string) (UserDomain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	user, err := us.GetUser(userID)
	if err != nil {
		return UserDomain.User{}, err
	}
	_, err = us.db.Exec(ctx, "DELETE FROM users WHERE id = $1", userID)
	if err != nil {
		return UserDomain.User{}, err
	}
	return user, nil
}

func (us *userStorage) GetUserForAuth(user UserDomain.UserRequest) (UserDomain.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var authUser UserDomain.User

	row := us.db.QueryRow(ctx, "SELECT id, name, email, password FROM users WHERE email = $1", user.Email)

	err := row.Scan(&authUser.ID, &authUser.Name, &authUser.Email, &authUser.Password)

	if err != nil {
		return UserDomain.User{}, err
	}

	return authUser, nil
}
