package service

import (
	"context"
	"errors"

	"github.com/alexedwards/argon2id"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/rs/zerolog"
)

// authService is the implementation of domain.AuthService.
// Handles user authentication, registration, and token management.
type authService struct {
	authRepo  domain.AuthRepository
	userRepo  domain.UserRepository
	logger    *zerolog.Logger
	dummyHash string // Used to prevent timing attacks
}

// NewAuthService creates a new authentication service with the given repositories.
func NewAuthService(authRepo domain.AuthRepository, userRepo domain.UserRepository, logger *zerolog.Logger) domain.AuthService {
	dummyHash, err := hashPassword("password")
	if err != nil {
		panic("failed to create dummy hash for auth service")
	}
	childLogger := logger.With().Str("service", "auth").Logger()
	return &authService{
		authRepo:  authRepo,
		userRepo:  userRepo,
		logger:    &childLogger,
		dummyHash: dummyHash,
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
		return nil, &domain.InternalServerError{Message: "Failed to process registration"}
	}
	user.PasswordHash = &hashedPassword
	if err := s.userRepo.Create(ctx, &user); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, &domain.ValidationError{Field: "email", Message: "Email already registered"}
		}
		if errors.Is(err, repository.ErrDatabase) {
			return nil, &domain.InternalServerError{Message: "Registration failed"}
		}
		return nil, &domain.InternalServerError{Message: "Registration failed"}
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

	// Use dummy hash for timing attack prevention when user not found
	var hashToCompare string
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			// User not found - use dummy hash to maintain constant timing
			hashToCompare = s.dummyHash
		} else if errors.Is(err, repository.ErrDatabase) {
			// Database error - return internal error
			return nil, &domain.InternalServerError{Message: "Login failed"}
		} else {
			return nil, &domain.InternalServerError{Message: "Login failed"}
		}
	} else {
		hashToCompare = *passwordHash
	}

	// Always perform password comparison (constant time)
	match, _ := argon2id.ComparePasswordAndHash(userLogin.Password, hashToCompare)

	// Only proceed if user exists AND password matches
	if err == nil && match {
		token, refreshToken, err := issueTokens(*id)
		if err != nil {
			return nil, &domain.InternalServerError{Message: "Login failed"}
		}
		hashedRefreshToken := hashToken(refreshToken)
		err = s.authRepo.StoreRefreshTokenHash(ctx, *id, hashedRefreshToken)
		if err != nil {
			return nil, &domain.InternalServerError{Message: "Login failed"}
		}
		return &domain.TokenPairResponse{
			Token:        token,
			RefreshToken: refreshToken,
		}, nil
	}

	// Generic error for both "user not found" and "invalid password"
	return nil, &domain.UnauthorizedError{Message: "Invalid credentials"}
}

// Refresh exchanges a valid refresh token for a new token pair.
// Validates the refresh token against stored hash and expiry.
// Invalidates the old refresh token and issues new access + refresh tokens.
// Returns error if refresh token invalid or expired.
func (s *authService) Refresh(ctx context.Context, refreshToken string) (*domain.TokenPairResponse, error) {
	currentRefreshTokenHash := hashToken(refreshToken)
	userId, refreshTokenId, err := s.authRepo.GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx, currentRefreshTokenHash)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.UnauthorizedError{Message: "Invalid or expired refresh token"}
		}
		if errors.Is(err, repository.ErrDatabase) {
			return nil, &domain.InternalServerError{Message: "Token refresh failed"}
		}
		return nil, &domain.InternalServerError{Message: "Token refresh failed"}
	}

	jwtToken, newRefreshToken, err := issueTokens(*userId)
	if err != nil {
		return nil, &domain.InternalServerError{Message: "Token refresh failed"}
	}
	newRefreshTokenHash := hashToken(newRefreshToken)

	// Store new token first to avoid leaving user without valid tokens if delete fails
	err = s.authRepo.StoreRefreshTokenHash(ctx, *userId, newRefreshTokenHash)
	if err != nil {
		return nil, &domain.InternalServerError{Message: "Token refresh failed"}
	}

	// Clean up old token (non-critical if this fails)
	err = s.authRepo.DeleteRefreshTokenById(ctx, *refreshTokenId)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		// Log this but don't fail the request - user has valid new token
		// TODO: Add logging here
	}

	return &domain.TokenPairResponse{
		Token:        jwtToken,
		RefreshToken: newRefreshToken,
	}, nil
}

// Logout invalidates all refresh tokens for a user.
// User must re-authenticate to obtain new tokens.
// Returns error if token deletion fails.
func (s *authService) Logout(ctx context.Context, userId uint64) (*domain.LogoutResponse, error) {
	err := s.authRepo.DeleteRefreshTokenByUserId(ctx, userId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			// No tokens to delete - still consider it a successful logout
			return &domain.LogoutResponse{
				Success: true,
			}, nil
		}
		if errors.Is(err, repository.ErrDatabase) {
			return nil, &domain.InternalServerError{Message: "Logout failed"}
		}
		return nil, &domain.InternalServerError{Message: "Logout failed"}
	}
	return &domain.LogoutResponse{
		Success: true,
	}, nil
}
