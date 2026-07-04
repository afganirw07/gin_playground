package repository

import (
	"gin-playgroud/internal/company/entity"
	"database/sql"
)

type CompanyRepository interface {
	FindAll() ([]entity.Company, error)
	FindById(id string) (entity.Company, error)
	Create(user entity.Company) (entity.Company, error)
	Update(user entity.Company) (entity.Company, error)
	Deleted(id string)
}

type companyRepository struct {
	db *sql.DB
}

func NewCompanyRepository(db *sql.DB) CompanyRepository {
	return &companyRepository{db: db}
}

func (r *companyRepository) FindAll() ([]entity.Company, error) {
	rows, err := r.db.Query("SELECT id, name, email, address, employees FROM COMPANIES")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var companies []entity.Company
	for rows.Next() {
		var company entity.Company
		if err := rows.Scan(&company.ID, &company.Name, &company.Email, &company.Address, &company.Employees); err != nil {
			return nil, err
		}
		companies = append(companies, company)
	}

	return companies, nil
}

func (r *companyRepository) FindById(id string) (entity.Company, error) {
	rows, err := r.db.Query("SELECT id, name, email, address, employees FROM COMPANIES WHERE id = $1", id)
	if err != nil {
		return entity.Company{}, err
	}

	defer rows.Close()

	var company entity.Company
	for rows.Next() {
		if err := rows.Scan(&company.ID, &company.Name, &company.Email, &company.Address, &company.Employees); err != nil {
			return entity.Company{}, err
		}
	}

	return company, nil
}

func (r *companyRepository) Create(company entity.Company) (entity.Company, error) {
	rows, err := r.db.Query("INSERT INTO COMPANIES (id, name, email, address, employees) VALUES ($1, $2, $3, $4, $5) RETURNING id, name, email, address, employees", company.ID, company.Name, company.Email, company.Address, company.Employees)
	if err != nil {
		return entity.Company{}, err
	}

	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(&company.ID, &company.Name, &company.Email, &company.Address, &company.Employees); err != nil {
			return entity.Company{}, err
		}
	}

	return company, nil
}

func (r *companyRepository) Update(company entity.Company) (entity.Company, error) {
	rows, err := r.db.Query("UPDATE COMPANIES SET name = $1, email = $2 WHERE id = $3 RETURNING id, name, email, address, employees", company.Name, company.Email, company.ID)
	if err!= nil {
		return entity.Company{}, err
	}

	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(&company.ID, &company.Name, &company.Email, &company.Address, &company.Employees); err != nil {
			return entity.Company{}, err
		}
	}

	return company, nil
}

func (r *companyRepository) Deleted(id string) {
	r.db.Exec("DELETE FROM COMPANIES WHERE id = $1", id)
}