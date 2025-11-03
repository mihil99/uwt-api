package domain

import (
	"context"
	"time"
)

type User struct {
	Id           uint64
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
	Email        *string
	PasswordHash *string
	AuthType     AuthType
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetById(ctx context.Context, id uint64) (*User, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]User, error)
	Update(ctx context.Context, id uint64, user *User) error
	Delete(ctx context.Context, id uint64) error
}
