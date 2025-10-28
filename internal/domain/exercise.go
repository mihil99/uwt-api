package domain

import (
	"context"
	"time"
)

type Exercise struct {
	Id          uint    `db:"id"`
	UserId      *uint   `db:"user_id"`
	Title       string  `db:"title"`
	Description *string `db:"description"`
	IsPublic    bool    `db:"is_public"`
	TimeStamps
}

type ExerciseRepository interface {
	Create(ctx context.Context, exercise *Exercise) error
	GetById(ctx context.Context, id uint) (*Exercise, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]Exercise, error)
	Update(ctx context.Context, id uint, exercise *ExerciseUpdate) (*Exercise, error)
	Delete(ctx context.Context, id uint) error
}

type ExerciseService interface {
	Create(ctx context.Context, exercise *ExerciseCreate) error
	GetById(ctx context.Context, id uint) (*Exercise, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]Exercise, error)
	Update(ctx context.Context, id uint, exercise *ExerciseUpdate) (*Exercise, error)
	Delete(ctx context.Context, id uint) error
}

type ExerciseResponse struct {
	ObfuscatedId     uint      `json:"id"`
	ObfuscatedUserId *uint     `json:"userId,omitempty"`
	Title            string    `json:"title"`
	Description      *string   `json:"description,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	DeletedAt        time.Time `json:"deleted_at"`
}

type ExerciseCreate struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
	IsPublic    bool    `json:"is_public"`
}

type ExerciseUpdate struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	IsPublic    *bool   `json:"is_public,omitempty"`
}

type ExerciseCreateResponse ExerciseResponse
type ExerciseUpdateResponse ExerciseResponse
