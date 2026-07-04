package services

import (
	"gin-playgroud/internal/company/entity"
	"gin-playgroud/internal/company/repository"
)

type CompanyRepository interface {
	FindAll() ([]entity.Company, error)
	FindById(id string) (entity.Company, error)
	Create(user entity.Company) (entity.Company, error)
	Update(user entity.Company) (entity.Company, error)
	Deleted(id string)
}

type CompanyService struct {
	repository repository.CompanyRepository
}

func NewCompanyService(repository repository.CompanyRepository) CompanyService {
	return CompanyService{repository: repository}
}

func (s *CompanyService) FindAll() ([]entity.Company, error) {
	return s.repository.FindAll()
}

func (s *CompanyService) FindById(id string) (entity.Company, error) {
	return s.repository.FindById(id)
}

func (s *CompanyService) Create(user entity.Company) (entity.Company, error) {
	return s.repository.Create(user)
}

func (s *CompanyService) Update(user entity.Company) (entity.Company, error) {
	return s.repository.Update(user)
}

func (s *CompanyService) Deleted(id string) {
	s.repository.Deleted(id)
}

