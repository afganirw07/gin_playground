package repository

import (
	"gin-playgroud/internal/user/entity"
	"database/sql"
)

type UserRepository interface {
	// FindAll() []entity.User
	// FindById(id string) (entity.User, error)
	// Create(user entity.User) (entity.User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindAll() ([]entity.User, error) {
	rows, err := r.db.Query("SELECT id, name, email FROM USERS")
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []entity.User
	for rows.Next() {
		var user entity.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}