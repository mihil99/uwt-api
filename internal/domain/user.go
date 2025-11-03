package domain

import (
	"context"
	"time"
)

type User struct {
	Id           uint64     `db:"id"`
	CreatedAt    time.Time  `db:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"`
	DeletedAt    *time.Time `db:"deleted_at"`
	Email        *string    `db:"email"`
	PasswordHash *string    `db:"password_hash"`
	AuthType     AuthType   `db:"auth_type"`
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetById(ctx context.Context, id uint64) (*User, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]User, error)
	Update(ctx context.Context, id uint64, user *User) error
	Delete(ctx context.Context, id uint64) error
}
