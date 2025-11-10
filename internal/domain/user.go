package domain

import (
	"context"
	"time"
)

// User struct: represents a user in the system.
type User struct {
	// Id of the user, unobfuscated inside application
	Id uint64 `db:"id"`
	// CreatedAt timestamp
	CreatedAt time.Time `db:"created_at"`
	// UpdatedAt timestamp
	UpdatedAt time.Time `db:"updated_at"`
	// DeletedAt timestamp, nil if not deleted
	DeletedAt *time.Time `db:"deleted_at"`
	// Email of the user
	Email *string `db:"email"`
	// PasswordHash of the user, nil if using external auth
	PasswordHash *string `db:"password_hash"`
	// AuthType indicates the type of authentication used.
	AuthType AuthType `db:"auth_type"`
}

// UserCreate DTO for user registration
type UserCreate struct {
	// Email used to register user
	Email string `json:"email" binding:"required,email"`
	// Password used to register user
	Password string `json:"password" binding:"required,min=8,max=64"`
}

// UserCreateResponse DTO for user registration response
type UserCreateResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetById(ctx context.Context, id uint64) (*User, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]User, error)
	Update(ctx context.Context, id uint64, user *User) error
	Delete(ctx context.Context, id uint64) error
}
