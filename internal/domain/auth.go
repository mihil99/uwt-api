package domain

import (
	"context"

	"github.com/golang-jwt/jwt/v5"
)

type UserCreate struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8,max=64"`
}

type UserLogin struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UserLogout struct {
	Token        *string `json:"token"`
	RefreshToken *string `json:"refresh_token"`
}

type UserRefresh struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type UserResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type AuthResponse struct {
	Success      bool    `json:"success"`
	Token        *string `json:"token,omitempty"`
	RefreshToken *string `json:"refresh_token,omitempty"`
}

type UserCreateResponse UserResponse
type UserLoginResponse UserResponse
type UserLogoutResponse UserResponse

type AuthRepository interface {
	CreateUser(ctx context.Context, user *User) error
	GetPasswordHashAndIdByEmail(ctx context.Context, email string) (*string, *uint64, error)
	StoreRefreshTokenHash(ctx context.Context, userId uint64, token_hash string) error
	GetUserIdByRefreshTokenHash(ctx context.Context, token_hash string) (*uint64, error)
	DeleteRefreshTokenForUser(ctx context.Context, userId uint64) error
}

type AuthService interface {
	Register(ctx context.Context, userCreate *UserCreate) (*UserCreateResponse, error)
	Login(ctx context.Context, userLogin *UserLogin) (*AuthResponse, error)
	Refresh(ctx context.Context, refreshToken string) (*AuthResponse, error)
	Logout(ctx context.Context, userId uint64) (*AuthResponse, error)
}

type AuthClaims struct {
	jwt.RegisteredClaims
}
