package repository

import (
	"database/sql"
	"healthcare/internal/model"
)

type UserRepository interface {
	Register(input model.User) error
	FindUserByEmail(email string) (*model.User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Register(input model.User) error {
	query := `INSERT INTO users (name, email, password, role) VALUES ($1, $2, $3, $4)`
	
	_, err := r.db.Exec(query, input.Name, input.Email, input.Password, input.Role)
	if err != nil {
		return err
	}

	return nil
}

func (r *userRepository) FindUserByEmail(email string) (*model.User, error) {
	query := `SELECT * FROM users WHERE email = $1`

	row := r.db.QueryRow(query, email)

	var user model.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.Role, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err 
	}

	return &user, nil
}