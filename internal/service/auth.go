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

// hashPassword hashes a plaintext password using Argon2id with default parameters.
func hashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

// issueTokens generates a JWT access token and refresh token for a user.
// Returns the signed JWT, refresh token, and any error.
func issueTokens(userId uint64) (string, string, error) {
	signedJwt, err := createJwtToken(userId)
	if err != nil {
		return "", "", err
	}
	refreshToken, err := generateRefreshToken(32)
	if err != nil {
		return "", "", err
	}
	return signedJwt, refreshToken, nil
}

// createJwtToken generates a signed JWT access token for a user.
// Token contains obfuscated user ID and expires after 15 minutes.
// Signed using HS512 algorithm with secret from config.
func createJwtToken(userId uint64) (string, error) {
	cfg := config.Get()
	obfuscatedUserId := hide.Default.Uint64Obfuscate(userId)
	jwtToken := jwt.NewWithClaims(
		jwt.SigningMethodHS512,
		domain.AuthClaims{
			RegisteredClaims: jwt.RegisteredClaims{
				IssuedAt:  jwt.NewNumericDate(time.Now()),
				NotBefore: jwt.NewNumericDate(time.Now()),
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			},
			UserId: fmt.Sprintf("%d", obfuscatedUserId),
		},
	)
	signedJwt, err := jwtToken.SignedString([]byte(cfg.Security.JWTSecret))
	if err != nil {
		return "", err
	}
	return signedJwt, nil
}

// generateRefreshToken creates a cryptographically secure random refresh token.
// Token is base64 URL-encoded and has the specified length in bytes.
func generateRefreshToken(length int) (string, error) {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(b), nil
}

// hashToken hashes a token using SHA-256.
// Used for hashing refresh tokens before database storage.
// Returns base64 URL-encoded hash.
func hashToken(token string) string {
	hasher := sha256.New()
	hasher.Write([]byte(token))
	hashBytes := hasher.Sum(nil)
	return base64.URLEncoding.EncodeToString(hashBytes)
}
