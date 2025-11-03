package domain

import (
	"context"
	"time"
)

type Exercise struct {
	Id          uint64     `db:"id"`
	UserId      *uint64    `db:"user_id"`
	Title       string     `db:"title"`
	Description *string    `db:"description"`
	IsPublic    bool       `db:"is_public"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at"`
}

type ExercisePatch struct {
	Title       *string `db:"title"`
	Description *string `db:"description"`
	IsPublic    *bool   `db:"is_public"`
}

type ExerciseRepository interface {
	Create(ctx context.Context, exercise *Exercise) error
	GetById(ctx context.Context, id uint64) (*Exercise, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]Exercise, error)
	Update(ctx context.Context, id uint64, patch *ExercisePatch) (*Exercise, error)
	Delete(ctx context.Context, id uint64) error
}

type ExerciseService interface {
	Create(ctx context.Context, exercise *ExerciseCreate) (*ExerciseCreateResponse, error)
	GetById(ctx context.Context, id uint64) (*ExerciseResponse, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]ExerciseResponse, error)
	Update(ctx context.Context, id uint64, exercise *ExerciseUpdate) (*ExerciseUpdateResponse, error)
	Delete(ctx context.Context, id uint64) error
}

type ExerciseResponse struct {
	Id          Id         `json:"id"`
	UserId      *Id        `json:"userId,omitempty"`
	Title       string     `json:"title"`
	Description *string    `json:"description"`
	IsPublic    bool       `json:"is_public"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

type ExerciseUri struct {
	Id Id `uri:"exerciseId" binding:"required"`
}

type ExerciseCreate struct {
	Title       string  `json:"title" binding:"required,min=1,max=255"`
	Description *string `json:"description" binding:"omitempty,max=1000"`
	IsPublic    bool    `json:"is_public"`
}

type ExerciseUpdate struct {
	Title       *string `json:"title,omitempty" binding:"omitempty,min=1,max=255"`
	Description *string `json:"description,omitempty" binding:"omitempty,max=1000"`
	IsPublic    *bool   `json:"is_public,omitempty"`
}

type ExerciseCreateResponse ExerciseResponse
type ExerciseUpdateResponse ExerciseResponse
