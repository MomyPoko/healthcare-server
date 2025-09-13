package service

import (
	"healthcare/internal/model"
	"healthcare/internal/repository"
)

type UserResponse struct {
	User  model.User
	Token string
}

type AuthService interface {
	Register(input model.User) (*UserResponse, error)
	Login(email, password string) (*UserResponse, error)
}

type authService struct {
	db           repository.UserRepository
	tokenManager TokenManager
}

func NewAuthService(db repository.UserRepository, secret string) AuthService {
	tokenManager := NewTokenManager(secret)
	return &authService{
		db:			  db,	
		tokenManager: tokenManager,
	}
}