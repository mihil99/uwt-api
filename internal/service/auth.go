package service

import (
	"context"

	"github.com/mihil99/uwt-api/internal/domain"
)

type AuthService struct {
	repo domain.AuthRepository
}

func NewAuthService(repo domain.AuthRepository) domain.AuthService {
	return &AuthService{
		repo: repo,
	}
}

func (s *AuthService) Register(ctx context.Context, userCreate *domain.UserCreate) (*domain.UserResponse, error) {
	user := domain.User{
		Email:    &userCreate.Email,
		AuthType: domain.AuthTypeBasic,
	}
	hashedPassword, err := hashPassword(userCreate.Password)
}

func hashPassword(password string) (string, error) {
	// TODO: implement this
	return "", nil
}
