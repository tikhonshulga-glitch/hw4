package userservice

import (
	"fmt"
	UserDomain "hwproject/internal/domain/users/models"

	"golang.org/x/crypto/bcrypt"
)

type UserStorage interface {
	GetUsers() map[string]UserDomain.User
	CreateUser(user UserDomain.User) (UserDomain.User, error)
	GetUser(userUID string) (UserDomain.User, error)
	UpdateUser(user UserDomain.User) (UserDomain.User, error)
	DeleteUser(userUID string) (UserDomain.User, error)
	GetUserForAuth(user UserDomain.UserRequest) (UserDomain.User, error)
}

type UserService struct {
	db UserStorage
}

func NewUserService(db UserStorage) *UserService {
	return &UserService{
		db: db,
	}
}

func (us *UserService) LoginUser(userReq UserDomain.UserRequest) (UserDomain.User, error) {
	userInDB, err := us.db.GetUserForAuth(userReq)
	if err != nil {
		return UserDomain.User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(userInDB.Password), []byte(userReq.Password)); err != nil {
		return UserDomain.User{}, fmt.Errorf("invalid password")
	}

	fmt.Println(userInDB)

	return userInDB, nil
}

func (us *UserService) CreateUser(user UserDomain.User) (UserDomain.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return UserDomain.User{}, err
	}
	user.Password = string(hash)

	createdUser, err := us.db.CreateUser(user)
	if err != nil {
		return UserDomain.User{}, err
	}

	fmt.Println(createdUser)

	return createdUser, nil
}
