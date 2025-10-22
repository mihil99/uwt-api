package domain

import "context"

type User struct {
	Id uint
	TimeStamps
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetById(ctx context.Context, id uint) (*User, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]User, error)
	Update(ctx context.Context, id uint, user *User) error
	Delete(ctx context.Context, id uint) error
}
