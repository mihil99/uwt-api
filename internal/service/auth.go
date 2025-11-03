package service

import (
	"context"

	"github.com/alexedwards/argon2id"
	"github.com/mihil99/uwt-api/internal/domain"
)

type authService struct {
	repo domain.AuthRepository
}

func NewAuthService(repo domain.AuthRepository) domain.AuthService {
	return &authService{
		repo: repo,
	}
}

func (s *authService) Register(ctx context.Context, userCreate *domain.UserCreate) (*domain.UserCreateResponse, error) {
	user := domain.User{
		Email:    &userCreate.Email,
		AuthType: domain.AuthTypeBasic,
	}
	hashedPassword, err := hashPassword(userCreate.Password)
	if err != nil {
		return nil, err
	}
	user.PasswordHash = &hashedPassword
	if err := s.repo.CreateUser(ctx, &user); err != nil {
		return nil, err
	}
	return &domain.UserCreateResponse{
		Success: true,
		Message: "User created successfully",
	}, nil
}

func (s *authService) Login(ctx context.Context, userLogin *domain.UserLogin) (*domain.AuthResponse, error) {
	passwordHash, id, err := s.repo.GetPasswordHashAndIdByEmail(ctx, userLogin.Email)
	if err != nil {
		return nil, err
	}
	match, err := argon2id.ComparePasswordAndHash(userLogin.Password, *passwordHash)
	if err != nil {
		return nil, err
	}
	if match {
		token, refreshToken := issueTokens(*id)
		return &domain.AuthResponse{
			Success:      true,
			Token:        &token,
			RefreshToken: &refreshToken,
		}, nil
	}
	return &domain.AuthResponse{
		Success: false,
	}, nil
}

func hashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func issueTokens(userId uint64) (string, string) {
	return "token", "refreshToken"
}
