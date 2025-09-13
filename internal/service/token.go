package service

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenManager interface {
	CreateToken(userID int64, name string, role string, duration time.Duration) (string, error)
	VerifyToken(token string) (*TokenClaims,error)
}

type JWTManager struct {
	sign string
}

type TokenClaims struct {
	UserID 	int64  `json:"user_id"`
	Name 	string `json:"name"`
	Role 	string `json:"role"`
	jwt.RegisteredClaims
}

func NewTokenManager(secret_key string) TokenManager {
	return &JWTManager{sign: secret_key}
}

func (m *JWTManager) CreateToken(userID int64, name string, role string, duration time.Duration) (string, error) {
	claims := &TokenClaims{
		UserID: userID,
		Name: 	name,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(duration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": claims.UserID,
		"name":    claims.Name,
		"role":    claims.Role,
	})
	return token.SignedString([]byte(m.sign))
}

func (m *JWTManager) VerifyToken(token string) (*TokenClaims, error) {
	claims := &TokenClaims{}

	decodedToken, err := jwt.ParseWithClaims(token, claims, func (t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpect signin method")
		}
		return []byte(m.sign), nil
	})

	if err != nil {
		return nil, err
	}

	if !decodedToken.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}