package services

import (
	"gin-playgroud/internal/user/entity"
	"gin-playgroud/internal/user/repository"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type UserService interface {
	FindAll() ([]entity.User, error)
	FindById(id string) (entity.User, error)
	Create(user entity.User) (entity.User, error)
	Update(user entity.User) (entity.User, error)
	Deleted(id string)
}

type userService struct {
	repository repository.UserRepository
}

func NewUserService(repository repository.UserRepository) UserService {
	return &userService{repository: repository}
}

func (s *userService) FindAll() ([]entity.User, error) {
	return s.repository.FindAll()
}

func (s *userService) FindById(id string) (entity.User, error) {
	return s.repository.FindById(id)
}

func (s *userService) Create(user entity.User) (entity.User, error) {
	user.ID = uuid.New().String()
	password, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return entity.User{}, err
	}
	user.Password = string(password)
	return s.repository.Create(user)
}

func (s *userService) Update(user entity.User) (entity.User, error) {
	return s.repository.Update(user)
}

func (s *userService) Deleted(id string) {
	s.repository.Deleted(id)
}
