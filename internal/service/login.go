package service

import (
	"errors"
	"time"
)

func (s *authService) Login(email, password string) (*UserResponse, error) {
	if email == "" || password == "" {
		return nil, errors.New("missing email or password")
	}

	user, err := s.db.FindUserByEmail(email)
	if err != nil || user == nil {
		return nil, errors.New("invalid email or password") 
	}

	err = VerifyPasswordHash(password, user.Password)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	token, err := s.tokenManager.CreateToken(user.ID, user.Name, user.Role, time.Hour*24)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &UserResponse{
		User:  *user,
		Token: token,
	}, nil
}