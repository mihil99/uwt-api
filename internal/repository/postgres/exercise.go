// Package postgres provides PostgreSQL repository implementations.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
)

// exerciseRepository is the PostgreSQL implementation of domain.ExerciseRepository.
type exerciseRepository struct {
	db *pgxpool.Pool
	tx pgx.Tx
}

// NewExerciseRepository creates a new PostgreSQL-backed exercise repository.
func NewExerciseRepository(db *pgxpool.Pool) domain.ExerciseRepository {
	return &exerciseRepository{
		db: db,
		tx: nil,
	}
}

func (r *exerciseRepository) querier() interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
} {
	if r.tx != nil {
		return r.tx
	}
	return r.db
}

// Create inserts a new exercise into the database.
// Mutates the exercise pointer to populate id and timestamps from the database.
func (r *exerciseRepository) Create(ctx context.Context, ex *domain.Exercise) error {
	queryStr := `
			INSERT INTO exercises (user_id, title, description, body_part, exercise_type, equipment, is_public)
			VALUES (@userId, @title, @description, @body_part, @exercise_type, @equipment, @is_public)
			RETURNING id, user_id, title, description, body_part, exercise_type, equipment, is_public, created_at, updated_at, deleted_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"userId":        ex.UserId,
		"title":         ex.Title,
		"description":   ex.Description,
		"body_part":     ex.BodyPart.String(),
		"exercise_type": ex.ExerciseType.String(),
		"equipment":     ex.Equipment.String(),
		"is_public":     ex.IsPublic,
	})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	createdEx, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	*ex = createdEx
	return nil
}

// GetById retrieves an exercise by ID.
// Only returns exercises that are not soft-deleted (deleted_at IS NULL).
// Returns error if exercise not found.
func (r *exerciseRepository) GetById(ctx context.Context, id uint64) (*domain.Exercise, error) {
	queryStr := `
		SELECT id, user_id, title, description, body_part, exercise_type, equipment, is_public, created_at, updated_at, deleted_at
		FROM exercises
		WHERE id=@id
			AND deleted_at IS NULL
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	ex, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	return &ex, nil
}

// List retrieves a paginated list of exercises.
// Limit defaults to 50 if nil, offset defaults to 0 if nil.
// Only returns exercises that are not soft-deleted (deleted_at IS NULL).
// Results are ordered by id ascending.
// Returns empty slice if no exercises found.
func (r *exerciseRepository) List(ctx context.Context, limit *uint, offset *uint) ([]*domain.Exercise, error) {
	var effectiveLimit, effectiveOffset uint
	if limit == nil {
		effectiveLimit = 50
	} else {
		effectiveLimit = *limit
	}
	if offset == nil {
		effectiveOffset = 0
	} else {
		effectiveOffset = *offset
	}

	queryStr := `
		SELECT id, user_id, title, description, body_part, exercise_type, equipment, is_public, created_at, updated_at, deleted_at
		FROM exercises
		WHERE deleted_at IS NULL
		ORDER BY id ASC
		LIMIT @limit
		OFFSET @offset
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"limit":  effectiveLimit,
		"offset": effectiveOffset,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	exercises, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.Exercise])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	if exercises == nil {
		return []*domain.Exercise{}, nil
	}
	return exercises, nil
}

// Search retrieves a paginated exercise list with optional metadata and title filters.
func (r *exerciseRepository) Search(ctx context.Context, filters *domain.ExerciseListFilters, limit *uint, offset *uint) ([]*domain.Exercise, error) {
	var effectiveLimit, effectiveOffset uint
	if limit == nil {
		effectiveLimit = 50
	} else {
		effectiveLimit = *limit
	}
	if offset == nil {
		effectiveOffset = 0
	} else {
		effectiveOffset = *offset
	}

	var bodyPart *string
	var exerciseType *string
	var equipment *string
	var search *string
	if filters != nil {
		bodyPart = enumStringPtr(filters.BodyPart)
		exerciseType = enumStringPtr(filters.ExerciseType)
		equipment = enumStringPtr(filters.Equipment)
		search = filters.Search
	}

	queryStr := `
		SELECT id, user_id, title, description, body_part, exercise_type, equipment, is_public, created_at, updated_at, deleted_at
		FROM exercises
		WHERE deleted_at IS NULL
			AND (@body_part::body_part IS NULL OR body_part = @body_part::body_part)
			AND (@exercise_type::exercise_type IS NULL OR exercise_type = @exercise_type::exercise_type)
			AND (@equipment::equipment IS NULL OR equipment = @equipment::equipment)
			AND (@search::text IS NULL OR title ILIKE '%' || @search::text || '%')
		ORDER BY id ASC
		LIMIT @limit
		OFFSET @offset
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"body_part":     bodyPart,
		"exercise_type": exerciseType,
		"equipment":     equipment,
		"search":        search,
		"limit":         effectiveLimit,
		"offset":        effectiveOffset,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	exercises, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.Exercise])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if exercises == nil {
		return []*domain.Exercise{}, nil
	}
	return exercises, nil
}

// Update modifies an existing exercise using partial update (PATCH semantics).
// Only non-nil fields in the patch are updated.
// Only updates exercises that are not soft-deleted (deleted_at IS NULL).
// Returns the updated exercise with all fields.
func (r *exerciseRepository) Update(ctx context.Context, id uint64, ownerId uint64, patch *domain.ExercisePatch) (*domain.Exercise, error) {
	queryStr := `
		UPDATE exercises
		SET
			title = COALESCE(NULLIF(@title, ''), title),
			description = CASE
				WHEN @clear_description::boolean THEN NULL
				WHEN @description::text IS NOT NULL THEN @description::text
				ELSE description
			END,
			body_part = COALESCE(@body_part::body_part, body_part),
			exercise_type = COALESCE(@exercise_type::exercise_type, exercise_type),
			equipment = COALESCE(@equipment::equipment, equipment),
			is_public = COALESCE(@is_public, is_public)
		WHERE id=@id
			AND user_id=@owner_id
			AND deleted_at IS NULL
		RETURNING id, user_id, title, description, body_part, exercise_type, equipment, is_public, created_at, updated_at, deleted_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"title":             patch.Title,
		"description":       patch.Description,
		"clear_description": patch.ClearDescription,
		"body_part":         enumStringPtr(patch.BodyPart),
		"exercise_type":     enumStringPtr(patch.ExerciseType),
		"equipment":         enumStringPtr(patch.Equipment),
		"is_public":         patch.IsPublic,
		"id":                id,
		"owner_id":          ownerId,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	exercises, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Exercise])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	if len(exercises) == 0 {
		return nil, r.resolveOwnershipError(ctx, id, ownerId)
	}
	return &exercises[0], nil
}

// Delete performs a soft delete on an exercise by setting deleted_at timestamp.
// Returns error if exercise not found (no rows affected).
func (r *exerciseRepository) Delete(ctx context.Context, id uint64, ownerId uint64) error {
	queryStr := `
		UPDATE exercises
		SET deleted_at = NOW()
		WHERE id=@id
			AND user_id=@owner_id
			AND deleted_at IS NULL
	`
	cmdTag, err := r.querier().Exec(ctx, queryStr, pgx.NamedArgs{
		"id":       id,
		"owner_id": ownerId,
	})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return r.resolveOwnershipError(ctx, id, ownerId)
	}
	return nil
}

func (r *exerciseRepository) resolveOwnershipError(ctx context.Context, id uint64, ownerId uint64) error {
	var dbOwnerId uint64
	err := r.querier().QueryRow(
		ctx,
		`SELECT user_id FROM exercises WHERE id=@id AND deleted_at IS NULL`,
		pgx.NamedArgs{"id": id},
	).Scan(&dbOwnerId)
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if dbOwnerId != ownerId {
		return repository.ErrForbidden
	}
	return repository.ErrNotFound
}

func enumStringPtr[T interface{ String() string }](value *T) *string {
	if value == nil {
		return nil
	}
	str := (*value).String()
	return &str
}

// Returns exerciseRepository with transaction support
func (r *exerciseRepository) WithTx(tx pgx.Tx) domain.ExerciseRepository {
	return &exerciseRepository{db: r.db, tx: tx}
}
