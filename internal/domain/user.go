package domain

import (
	"context"
	"time"
)

// User represents a user account in the system.
// Users can authenticate via email/password (basic auth) or external providers.
// Supports soft deletion via DeletedAt field.
type User struct {
	// Id of the user, unobfuscated inside application
	Id uint64 `db:"id"`
	// CreatedAt timestamp
	CreatedAt time.Time `db:"created_at"`
	// UpdatedAt timestamp
	UpdatedAt time.Time `db:"updated_at"`
	// DeletedAt timestamp, nil if not deleted (soft delete)
	DeletedAt *time.Time `db:"deleted_at"`
	// Email of the user, nullable for non-email auth methods
	Email *string `db:"email"`
	// PasswordHash of the user, nil if using external auth
	PasswordHash *string `db:"password_hash"`
	// AuthType indicates the type of authentication used (basic, oauth, etc.)
	AuthType AuthType `db:"auth_type"`
}

// UserPatch represents partial update fields for a user.
// Used for PATCH operations where only non-nil fields are updated.
type UserPatch struct {
	Email        *string   `db:"email"`
	PasswordHash *string   `db:"password_hash"`
	AuthType     *AuthType `db:"auth_type"`
}

// UserUri is the URI parameter binding for user endpoints.
type UserUri struct {
	Id Id `uri:"userId" binding:"required"`
}

// UserCreate is the request DTO for user registration.
// Contains the user's email and plaintext password which will be hashed before storage.
type UserCreate struct {
	// Email used to register user
	Email string `json:"email" binding:"required,email"`
	// Password used to register user (min 8, max 64 characters)
	Password string `json:"password" binding:"required,min=8,max=64"`
}

// UserCreateResponse is the response DTO for user registration.
// Returns success status and optional message.
type UserCreateResponse struct {
	// Success indicates whether the user was created successfully
	Success bool `json:"success"`
	// Message contains additional information about the registration
	Message string `json:"message,omitempty"`
}

// UserUpdate is the request DTO for profile updates.
type UserUpdate struct {
	Email    *string `json:"email,omitempty" binding:"omitempty,email"`
	Password *string `json:"password,omitempty" binding:"omitempty,min=8,max=64"`
}

// UserResponse is the sanitized response DTO for user profiles.
type UserResponse struct {
	Id        Id        `json:"id"`
	Email     *string   `json:"email,omitempty"`
	AuthType  AuthType  `json:"authType"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// UserRepository defines the interface for user data access operations.
// Implementations should handle database operations for user CRUD.
type UserRepository interface {
	// Create inserts a new user into the database.
	// If user.Email is nil, creates a minimal user with defaults.
	// Populates user.Id and timestamps upon successful creation.
	Create(ctx context.Context, user *User) error

	// GetById retrieves a user by their ID.
	// Returns error if user not found or soft deleted.
	GetById(ctx context.Context, id uint64) (*User, error)

	// List retrieves a paginated list of users.
	// Limit defaults to 50, offset defaults to 0 if not provided.
	// Excludes soft-deleted users.
	List(ctx context.Context, limit *uint, offset *uint) ([]*User, error)

	// Update modifies an existing user's data.
	Update(ctx context.Context, id uint64, patch *UserPatch) (*User, error)

	// Delete soft-deletes a user by setting their DeletedAt timestamp.
	// Returns error if user not found.
	Delete(ctx context.Context, id uint64) error
}

// UserService defines business logic operations for users.
type UserService interface {
	Create(ctx context.Context, userCreate *UserCreate) (*UserResponse, error)
	GetById(ctx context.Context, id uint64) (*UserResponse, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]UserResponse, error)
	Update(ctx context.Context, id uint64, userUpdate *UserUpdate) (*UserResponse, error)
	Delete(ctx context.Context, id uint64) error
}
