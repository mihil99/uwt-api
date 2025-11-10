package domain

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
)

// UserLogin is the request DTO for user authentication.
// Contains email and plaintext password for validation.
type UserLogin struct {
	// Email of the user attempting to login
	Email string `json:"email" binding:"required,email"`
	// Password in plaintext (will be compared against stored hash)
	Password string `json:"password" binding:"required,min=8,max=64"`
}

// UserLogout is the request DTO for user logout.
// Currently unused, logout is handled via userId from context.
type UserLogout struct {
	// Token is the access token to invalidate (optional)
	Token *string `json:"token"`
	// RefreshToken is the refresh token to invalidate (optional)
	RefreshToken *string `json:"refresh_token"`
}

// UserRefresh is the request DTO for refreshing access tokens.
// Contains the refresh token to exchange for a new token pair.
type UserRefresh struct {
	// RefreshToken to use for generating new access and refresh tokens
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// TokenPairResponse is the response DTO for authentication operations.
// Contains both access token (short-lived JWT) and refresh token (long-lived).
type TokenPairResponse struct {
	// Token is the JWT access token (15 minute expiry)
	Token string `json:"token"`
	// RefreshToken is used to obtain new access tokens (7 day expiry)
	RefreshToken string `json:"refresh_token"`
}

// LogoutResponse is the response DTO for logout operations.
type LogoutResponse struct {
	// Success indicates whether the operation completed successfully
	Success bool `json:"success"`
}

// AuthClaims represents the custom claims embedded in JWT tokens.
// Extends the standard JWT claims with user-specific data.
type AuthClaims struct {
	// RegisteredClaims contains standard JWT claims (exp, iat, nbf)
	jwt.RegisteredClaims
	// UserId is the obfuscated user ID embedded in the token
	UserId string `json:"userId"`
}

// AuthRepository defines the interface for authentication-related data access.
// Handles password verification and refresh token storage.
type AuthRepository interface {
	// GetPasswordHashAndIdByEmail retrieves the password hash and user ID for a given email.
	// Returns error if user not found or deleted.
	GetPasswordHashAndIdByEmail(ctx context.Context, email string) (*string, *uint64, error)

	// StoreRefreshTokenHash stores a hashed refresh token for a user.
	// Token hash is SHA-256 encoded. Sets 7-day expiration.
	StoreRefreshTokenHash(ctx context.Context, userId uint64, tokenHash string) error

	// GetUserIdByRefreshTokenHash retrieves the user ID associated with a refresh token hash.
	// Only returns valid (non-expired) tokens. Returns error if token not found or expired.
	GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx context.Context, tokenHash string) (*uint64, *uint64, error)

	// DeleteRefreshTokenForUser removes all refresh tokens for a user.
	// Used during logout to invalidate all sessions.
	DeleteRefreshTokenById(ctx context.Context, refreshTokeId uint64) error

	// DeleteRefreshTokenByUserId removes all refresh tokens for a given user ID.
	DeleteRefreshTokenByUserId(ctx context.Context, userId uint64) error
}

// AuthService defines the interface for authentication business logic.
// Handles user registration, login, token refresh, and logout operations.
type AuthService interface {
	// Register creates a new user account with email and password.
	// Hashes the password before storage and returns success status.
	Register(ctx context.Context, userCreate *UserCreate) (*UserCreateResponse, error)

	// Login authenticates a user and returns a token pair.
	// Verifies password and generates JWT access token + refresh token.
	Login(ctx context.Context, userLogin *UserLogin) (*TokenPairResponse, error)

	// Refresh exchanges a valid refresh token for a new token pair.
	// Invalidates the old refresh token and issues new ones.
	Refresh(ctx context.Context, refreshToken string) (*TokenPairResponse, error)

	// Logout invalidates all refresh tokens for a user.
	// User must re-authenticate to obtain new tokens.
	Logout(ctx context.Context, userId uint64) (*LogoutResponse, error)
}
