package service

import (
	"errors"
	"healthcare/internal/model"
	"time"
)

func (s *authService) Register(input model.User) (*UserResponse, error) {
	if input.Email == "" || input.Password == "" || input.Name == "" || input.Role == "" {
		return nil, errors.New("missing required fields: name, email, password, or role")
	}

	existingUser, err := s.db.FindUserByEmail(input.Email)
	if err == nil && existingUser != nil {
		return nil, errors.New("email already registered")
	}

	hashedPassword, err := HashPassword(input.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}
	input.Password = hashedPassword
	input.CreatedAt = time.Now()

	err = s.db.Register(input)
	if err != nil {
		return nil, errors.New("failed to create user")
	}

	return &UserResponse{
		User:  input,
	}, nil
}