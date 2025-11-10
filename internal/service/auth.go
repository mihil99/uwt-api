package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/c2h5oh/hide"
	"github.com/golang-jwt/jwt/v5"
	"github.com/mihil99/uwt-api/internal/config"
	"github.com/mihil99/uwt-api/internal/domain"
)

// authService is the implementation of domain.AuthService.
// Handles user authentication, registration, and token management.
type authService struct {
	authRepo domain.AuthRepository
	userRepo domain.UserRepository
}

// NewAuthService creates a new authentication service with the given repositories.
func NewAuthService(authRepo domain.AuthRepository, userRepo domain.UserRepository) domain.AuthService {
	return &authService{
		authRepo: authRepo,
		userRepo: userRepo,
	}
}

// Register creates a new user account with email and password.
// Hashes the password using Argon2id before storage.
// Returns error if user creation fails (e.g., duplicate email).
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
	if err := s.userRepo.Create(ctx, &user); err != nil {
		return nil, err
	}
	return &domain.UserCreateResponse{
		Success: true,
		Message: "User created successfully",
	}, nil
}

// Login authenticates a user and returns a token pair.
// Verifies the password using Argon2id comparison.
// Generates a JWT access token (15 min expiry) and refresh token (7 day expiry).
// Stores the hashed refresh token in the database.
// Returns error if credentials invalid or token generation fails.
func (s *authService) Login(ctx context.Context, userLogin *domain.UserLogin) (*domain.TokenPairResponse, error) {
	passwordHash, id, err := s.authRepo.GetPasswordHashAndIdByEmail(ctx, userLogin.Email)
	if err != nil {
		return nil, err
	}
	match, err := argon2id.ComparePasswordAndHash(userLogin.Password, *passwordHash)
	if err != nil {
		return nil, err
	}
	if match {
		token, refreshToken, err := issueTokens(*id)
		if err != nil {
			return nil, err
		}
		hashedRefreshToken := hashToken(refreshToken)
		err = s.authRepo.StoreRefreshTokenHash(ctx, *id, hashedRefreshToken)
		if err != nil {
			return nil, err
		}
		return &domain.TokenPairResponse{
			Token:        token,
			RefreshToken: refreshToken,
		}, nil
	}
	return nil, &domain.UnauthorizedError{Message: "Invalid password"}
}

// Refresh exchanges a valid refresh token for a new token pair.
// Validates the refresh token against stored hash and expiry.
// Invalidates the old refresh token and issues new access + refresh tokens.
// Returns error if refresh token invalid or expired.
func (s *authService) Refresh(ctx context.Context, refreshToken string) (*domain.TokenPairResponse, error) {
	refreshTokenHash := hashToken(refreshToken)
	userId, err := s.authRepo.GetUserIdByRefreshTokenHash(ctx, refreshTokenHash)
	if err != nil {
		return nil, err
	}
	token, newRefreshToken, err := issueTokens(*userId)
	if err != nil {
		return nil, err
	}
	hashedRefreshToken := hashToken(newRefreshToken)
	err = s.authRepo.DeleteRefreshTokenForUser(ctx, *userId)
	if err != nil {
		return nil, err
	}
	err = s.authRepo.StoreRefreshTokenHash(ctx, *userId, hashedRefreshToken)
	if err != nil {
		return nil, err
	}
	return &domain.TokenPairResponse{
		Token:        token,
		RefreshToken: newRefreshToken,
	}, nil
}

// Logout invalidates all refresh tokens for a user.
// User must re-authenticate to obtain new tokens.
// Returns error if token deletion fails.
func (s *authService) Logout(ctx context.Context, userId uint64) (*domain.LogoutResponse, error) {
	err := s.authRepo.DeleteRefreshTokenForUser(ctx, userId)
	if err != nil {
		return nil, err
	}
	return &domain.LogoutResponse{
		Success: true,
	}, nil
}
