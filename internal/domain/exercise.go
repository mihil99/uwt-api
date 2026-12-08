// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Exercise represents a workout exercise entity.
// Exercises can be user-created or public, and support soft deletion.
type Exercise struct {
	Id           uint64       `db:"id"`
	UserId       *uint64      `db:"user_id"`
	Title        string       `db:"title"`
	Description  *string      `db:"description"`
	BodyPart     BodyPart     `db:"body_part"`
	ExerciseType ExerciseType `db:"exercise_type"`
	Equipment    Equipment    `db:"equipment"`
	IsPublic     bool         `db:"is_public"`
	CreatedAt    time.Time    `db:"created_at"`
	UpdatedAt    time.Time    `db:"updated_at"`
	DeletedAt    *time.Time   `db:"deleted_at"`
}

// ExercisePatch represents partial update fields for an exercise.
// Used for PATCH operations where only non-nil fields are updated.
type ExercisePatch struct {
	Title            *string `db:"title"`
	Description      *string `db:"description"`
	ClearDescription bool    `db:"-"`
	BodyPart         *BodyPart
	ExerciseType     *ExerciseType
	Equipment        *Equipment
	IsPublic         *bool `db:"is_public"`
}

// ExerciseListFilters contains optional filters for exercise search/list endpoints.
type ExerciseListFilters struct {
	BodyPart     *BodyPart
	ExerciseType *ExerciseType
	Equipment    *Equipment
	Search       *string
}

// ExerciseRepository defines the interface for exercise data access operations.
type ExerciseRepository interface {
	Create(ctx context.Context, exercise *Exercise) error
	GetById(ctx context.Context, id uint64) (*Exercise, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]*Exercise, error)
	Search(ctx context.Context, filters *ExerciseListFilters, limit *uint, offset *uint) ([]*Exercise, error)
	Update(ctx context.Context, id uint64, ownerId uint64, patch *ExercisePatch) (*Exercise, error)
	Delete(ctx context.Context, id uint64, ownerId uint64) error
	WithTx(tx pgx.Tx) ExerciseRepository
}

// ExerciseService defines the interface for exercise business logic operations.
type ExerciseService interface {
	Create(ctx context.Context, exercise *ExerciseCreate) (*ExerciseResponse, error)
	GetById(ctx context.Context, id uint64) (*ExerciseResponse, error)
	List(ctx context.Context, limit *uint, offset *uint) ([]ExerciseResponse, error)
	Search(ctx context.Context, filters *ExerciseListFilters, limit *uint, offset *uint) ([]ExerciseResponse, error)
	Update(ctx context.Context, id uint64, exercise *ExerciseUpdate) (*ExerciseResponse, error)
	Delete(ctx context.Context, id uint64) error
}

// ExerciseResponse is the response DTO for exercise retrieval operations.
type ExerciseResponse struct {
	Id           Id           `json:"id"`
	UserId       *Id          `json:"userId,omitempty"`
	Title        string       `json:"title"`
	Description  *string      `json:"description"`
	BodyPart     BodyPart     `json:"body_part"`
	ExerciseType ExerciseType `json:"exercise_type"`
	Equipment    Equipment    `json:"equipment"`
	IsPublic     bool         `json:"is_public"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`
	DeletedAt    *time.Time   `json:"deleted_at"`
}

// ExerciseUri is the URI parameter binding for exercise endpoints.
type ExerciseUri struct {
	Id Id `uri:"exerciseId" binding:"required"`
}

// ExerciseCreate is the request DTO for exercise creation.
type ExerciseCreate struct {
	Title        string       `json:"title" binding:"required,min=1,max=255"`
	Description  *string      `json:"description" binding:"omitempty,max=1000"`
	BodyPart     BodyPart     `json:"body_part" binding:"omitempty,oneof=0 1 2 3 4 5 6 7"`
	ExerciseType ExerciseType `json:"exercise_type" binding:"omitempty,oneof=0 1 2 3 4"`
	Equipment    Equipment    `json:"equipment" binding:"omitempty,oneof=0 1 2 3 4 5 6 7 8"`
	IsPublic     bool         `json:"is_public"`
}

// ExerciseUpdate is the request DTO for exercise updates.
// All fields are optional for partial updates.
type ExerciseUpdate struct {
	Title          *string       `json:"title,omitempty" binding:"omitempty,min=1,max=255"`
	Description    *string       `json:"description,omitempty" binding:"omitempty,max=1000"`
	BodyPart       *BodyPart     `json:"body_part,omitempty" binding:"omitempty,oneof=0 1 2 3 4 5 6 7"`
	ExerciseType   *ExerciseType `json:"exercise_type,omitempty" binding:"omitempty,oneof=0 1 2 3 4"`
	Equipment      *Equipment    `json:"equipment,omitempty" binding:"omitempty,oneof=0 1 2 3 4 5 6 7 8"`
	DescriptionSet bool          `json:"-"`
	IsPublic       *bool         `json:"is_public,omitempty"`
}
