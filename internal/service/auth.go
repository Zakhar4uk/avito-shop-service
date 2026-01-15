package service

import (
	"balance-service/internal/errors"
	"balance-service/internal/model"
	"balance-service/internal/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	users repository.UserRepository
}

func NewAuthService(users repository.UserRepository) *AuthService {
	return &AuthService{users: users}
}

func (s *AuthService) Authenticate(username, password string) (*model.User, error) {
	u, err := s.users.GetByUsername(username)

	if err == errors.ErrUserNotFound {
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}

		user := &model.User{
			UserName:     username,
			PasswordHash: string(hash),
			Coins:        1000,
		}

		if err := s.users.Create(user); err != nil {
			return nil, err
		}
		return user, nil
	}

	if err != nil {
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(u.PasswordHash),
		[]byte(password),
	); err != nil {
		return nil, errors.ErrInvalidCredentials
	}

	return u, nil
}

func GenerateToken(userID int64, secret string) (string, error) {
	claims := Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}
