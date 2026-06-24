package services

import (
	"gin-playgroud/internal/user/entity"
	"gin-playgroud/internal/user/repository"
)

type UserService interface {
	FindAll() ([]entity.User, error)
}

type userService struct {
	repository repository.UserRepository
}

func NewUserService(repository repository.UserRepository) UserService {
	return &userService{repository: repository}
}
