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
	UserSourced bool    `db:"user_sourced"`
	TimeStamps
}

type ExerciseRepository interface {
	Create(ctx context.Context, exercise *Exercise) error
	GetById(ctx context.Context, id uint) (*Exercise, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]Exercise, error)
	Update(ctx context.Context, id uint, exercise *Exercise) error
	Delete(ctx context.Context, id uint) error
}

type ExerciseResponse struct {
	ObfuscatedId     uint      `json:"id"`
	ObfuscatedUserId *uint     `json:"userId,omitempty"`
	Title            string    `json:"title"`
	Description      *string   `json:"description,omitempty"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type CreateExerciseRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
}

type UpdateExerciseRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
}

type CreatedExerciseResponse ExerciseResponse

type UpdatedExerciseResponse CreatedExerciseResponse
