package domain

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
)

// UserLogin DTO for user login request
type UserLogin struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=64"`
}

// UserLogout DTO for user logout request (currently unused)
type UserLogout struct {
	Token        *string `json:"token"`
	RefreshToken *string `json:"refresh_token"`
}

// UserRefresh DTO for refresh token request
type UserRefresh struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// TokenPairResponse DTO for authentication responses containing access and refresh tokens
type TokenPairResponse struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

// AuthResponse DTO for simple success responses (e.g., logout)
type AuthResponse struct {
	Success bool `json:"success"`
}

// AuthClaims represents JWT claims for authenticated users
type AuthClaims struct {
	jwt.RegisteredClaims
	UserId string `json:"userId"`
}

type AuthRepository interface {
	GetPasswordHashAndIdByEmail(ctx context.Context, email string) (*string, *uint64, error)
	StoreRefreshTokenHash(ctx context.Context, userId uint64, token_hash string) error
	GetUserIdByRefreshTokenHash(ctx context.Context, token_hash string) (*uint64, error)
	DeleteRefreshTokenForUser(ctx context.Context, userId uint64) error
}

type AuthService interface {
	Register(ctx context.Context, userCreate *UserCreate) (*UserCreateResponse, error)
	Login(ctx context.Context, userLogin *UserLogin) (*TokenPairResponse, error)
	Refresh(ctx context.Context, refreshToken string) (*TokenPairResponse, error)
	Logout(ctx context.Context, userId uint64) (*AuthResponse, error)
}
