package repository

import (
	"gin-playgroud/internal/user/entity"
	"database/sql"
)

type UserRepository interface {
    FindAll() ([]entity.User, error)
    FindById(id string) (entity.User, error)
    Create(user entity.User) (entity.User, error)
	Update(user entity.User) (entity.User, error)
	Deleted(id string)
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

func (r *userRepository) FindById(id string) (entity.User, error) {
	rows, err := r.db.Query("SELECT id, name, email FROM USERS WHERE id = $1", id)
	if err != nil {
		return entity.User{}, err
	}

	defer rows.Close()

	var user entity.User
	for rows.Next() {
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return entity.User{}, err
		}
	}

	return user, nil
}

func (r *userRepository) Create(user entity.User) (entity.User, error) {
	rows, err := r.db.Query("INSERT INTO USERS (id, name, email, password) VALUES ($1, $2, $3, $4) RETURNING id, name, email", user.ID, user.Name, user.Email, user.Password)
	if err != nil {
		return entity.User{}, err
	}

	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return entity.User{}, err
		}
	}

	return user, nil
}

func (r *userRepository) Update(user entity.User) (entity.User, error) {
	rows, err := r.db.Query("UPDATE USERS SET name = $1, email = $2 WHERE id = $3 RETURNING id, name, email", user.Name, user.Email, user.ID)
	if err != nil {
		return entity.User{}, err
	}

	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(&user.ID, &user.Name, &user.Email); err != nil {
			return entity.User{}, err
		}
	}

	return user, nil
}

func (r *userRepository) Deleted(id string) {
	r.db.Exec("DELETE FROM USERS WHERE id = $1", id)
}