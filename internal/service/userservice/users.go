package userservice

import (
	"fmt"
	UsersInMemory "hwproject/internal/domain/users/models"

	"golang.org/x/crypto/bcrypt"
)

type UserStorage interface {
	GetUsers() map[string]UsersInMemory.User
	CreateUser(user UsersInMemory.User) (UsersInMemory.User, error)
	GetUser(userID string) (UsersInMemory.User, error)
	UpdateUser(user UsersInMemory.User) (UsersInMemory.User, error)
	DeleteUser(userID string) (UsersInMemory.User, error)
	GetUserForAuth(user UsersInMemory.UserRequest) (UsersInMemory.User, error)
}

type UserService struct {
	db UserStorage
}

func NewUserService(db UserStorage) *UserService {
	return &UserService{
		db: db,
	}
}

func (us *UserService) LoginUser(userReq UsersInMemory.UserRequest) (UsersInMemory.User, error) {
	userInDB, err := us.db.GetUserForAuth(userReq)
	if err != nil {
		return UsersInMemory.User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userInDB.Password), []byte(userReq.Password)); err != nil {
		return UsersInMemory.User{}, fmt.Errorf("invalid password")
	}

	fmt.Println(userInDB)

	return userInDB, nil
}

func (us *UserService) CreateUser(user UsersInMemory.User) (UsersInMemory.User, error) {

	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return UsersInMemory.User{}, err
	}
	user.Password = string(hash)

	createdUser, err := us.db.CreateUser(user)
	if err != nil {
		return UsersInMemory.User{}, err
	}

	fmt.Println(createdUser)

	return createdUser, nil
}
