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
		logger.Panic().Err(err).Msg("failed to create dummy hash for auth service")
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
	if userCreate == nil {
		return nil, &domain.ValidationError{Field: "user", Message: "User payload is required"}
	}

	email, validationErr := normalizeEmail(userCreate.Email)
	if validationErr != nil {
		return nil, validationErr
	}
	if validationErr := validatePassword(userCreate.Password); validationErr != nil {
		return nil, validationErr
	}

	user := domain.User{
		Email:    &email,
		AuthType: domain.AuthTypeBasic,
	}
	hashedPassword, err := hashPassword(userCreate.Password)
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to hash password")
		return nil, &domain.InternalServerError{Message: "Failed to process registration"}
	}
	user.PasswordHash = &hashedPassword
	if err := s.userRepo.Create(ctx, &user); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			s.logger.Warn().
				Str("email", *user.Email).
				Msg("registration failed: email already exists")
			return nil, &domain.ConflictError{Resource: "email", Message: "Email already registered"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "register").
			Str("email", *user.Email).
			Msg("failed to create user")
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

	userExists := true
	// Use dummy hash for timing attack prevention when user not found.
	var hashToCompare string
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			// User not found - use dummy hash to maintain constant timing.
			s.logger.Info().
				Str("email", userLogin.Email).
				Msg("login attempt for non-existent email")
			userExists = false
			hashToCompare = s.dummyHash
		} else {
			// Database or other error - log with context.
			s.logger.Error().
				Err(err).
				Str("operation", "login").
				Str("email", userLogin.Email).
				Msg("failed to retrieve password hash")
			return nil, &domain.InternalServerError{Message: "Login failed"}
		}
	} else {
		if passwordHash == nil || id == nil {
			s.logger.Error().
				Str("operation", "login").
				Str("email", userLogin.Email).
				Msg("missing credentials in auth repository response")
			return nil, &domain.InternalServerError{Message: "Login failed"}
		}
		hashToCompare = *passwordHash
	}

	// Always perform password comparison (constant time).
	match, _ := argon2id.ComparePasswordAndHash(userLogin.Password, hashToCompare)

	// Only proceed if user exists and password matches.
	if userExists && match {
		token, refreshToken, err := issueTokens(*id)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to issue tokens")
			return nil, &domain.InternalServerError{Message: "Login failed"}
		}
		hashedRefreshToken := hashToken(refreshToken)
		err = s.authRepo.StoreRefreshTokenHash(ctx, *id, hashedRefreshToken)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to store refresh token")
			return nil, &domain.InternalServerError{Message: "Login failed"}
		}
		s.logger.Info().Msg("refresh token stored, user logged in")
		return &domain.TokenPairResponse{
			Token:        token,
			RefreshToken: refreshToken,
		}, nil
	}

	// Generic error for both "user not found" and "invalid password".
	s.logger.Info().
		Str("email", userLogin.Email).
		Msg("invalid login credentials")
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
			s.logger.Info().Err(err).Msg("failed to find user_id and refresh_token_id by refresh token hash")
			return nil, &domain.UnauthorizedError{Message: "Invalid or expired refresh token"}
		}
		s.logger.Error().Err(err).Msg("failed to get user_id and refresh_token_id by refresh token hash")
		return nil, &domain.InternalServerError{Message: "Token refresh failed"}
	}

	jwtToken, newRefreshToken, err := issueTokens(*userId)
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to issue new tokens during refresh")
		return nil, &domain.InternalServerError{Message: "Token refresh failed"}
	}
	newRefreshTokenHash := hashToken(newRefreshToken)

	// Store new token first to avoid leaving user without valid tokens if delete fails
	err = s.authRepo.StoreRefreshTokenHash(ctx, *userId, newRefreshTokenHash)
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to store new refresh token during refresh")
		return nil, &domain.InternalServerError{Message: "Token refresh failed"}
	}

	// Clean up old token (non-critical if this fails)
	err = s.authRepo.DeleteRefreshTokenById(ctx, *refreshTokenId)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		s.logger.Warn().Err(err).
			Uint64("refresh_token_id", *refreshTokenId).
			Msg("Failed to delete old refresh token during refresh")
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
			s.logger.Info().Err(err).Msg("failed to find user, still \"logging out\"")
			return &domain.LogoutResponse{
				Success: true,
			}, nil
		}
		s.logger.Error().Err(err).Msg("failed to delete refresh tokens during logout")
		return nil, &domain.InternalServerError{Message: "Logout failed"}
	}
	s.logger.Info().Uint64("user_id", userId).Msg("logout success")
	return &domain.LogoutResponse{
		Success: true,
	}, nil
}
