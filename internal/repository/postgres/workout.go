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

// workoutRepository is the PostgreSQL implementation of domain.WorkoutRepository.
type workoutRepository struct {
	db *pgxpool.Pool
	tx pgx.Tx
}

// NewWorkoutRepository creates a new PostgreSQL-backed workout repository.
func NewWorkoutRepository(db *pgxpool.Pool) domain.WorkoutRepository {
	return &workoutRepository{
		db: db,
		tx: nil,
	}
}

func (r *workoutRepository) querier() interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
} {
	if r.tx != nil {
		return r.tx
	}
	return r.db
}

// Create inserts a new workout into the database.
// Mutates the workout pointer to populate id and timestamps from the database.
func (r *workoutRepository) Create(ctx context.Context, workout *domain.Workout) error {
	queryStr := `
		INSERT INTO workouts (user_id, title, is_public)
		VALUES (@user_id, @title, @is_public)
		RETURNING id, user_id, title, is_public, created_at, updated_at, deleted_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"user_id":   workout.UserId,
		"title":     workout.Title,
		"is_public": workout.IsPublic,
	})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	createdWorkout, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Workout])
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	*workout = createdWorkout
	return nil
}

// GetById retrieves a workout by ID.
// Only returns workouts that are not soft-deleted (deleted_at IS NULL).
// Returns error if workout not found.
func (r *workoutRepository) GetById(ctx context.Context, id uint64) (*domain.Workout, error) {
	queryStr := `
		SELECT id, user_id, title, is_public, created_at, updated_at, deleted_at
		FROM workouts
		WHERE id=@id
			AND deleted_at IS NULL
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	workout, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Workout])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	return &workout, nil
}

// List retrieves a paginated list of workouts.
// Limit defaults to 50 if nil, offset defaults to 0 if nil.
// Only returns workouts that are not soft-deleted (deleted_at IS NULL).
// Results are ordered by id ascending.
// Returns empty slice if no workouts found.
func (r *workoutRepository) List(ctx context.Context, limit *uint, offset *uint) ([]*domain.Workout, error) {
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
		SELECT id, user_id, title, is_public, created_at, updated_at, deleted_at
		FROM workouts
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

	workouts, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.Workout])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	if workouts == nil {
		return []*domain.Workout{}, nil
	}
	return workouts, nil
}

// ListByOwner retrieves workouts owned by a user with an optional visibility filter.
func (r *workoutRepository) ListByOwner(ctx context.Context, ownerId uint64, isPublic *bool, limit *uint, offset *uint) ([]*domain.Workout, error) {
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
		SELECT id, user_id, title, is_public, created_at, updated_at, deleted_at
		FROM workouts
		WHERE deleted_at IS NULL
			AND user_id=@owner_id
			AND (@is_public::boolean IS NULL OR is_public=@is_public)
		ORDER BY id ASC
		LIMIT @limit
		OFFSET @offset
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"owner_id":  ownerId,
		"is_public": isPublic,
		"limit":     effectiveLimit,
		"offset":    effectiveOffset,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	workouts, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.Workout])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if workouts == nil {
		return []*domain.Workout{}, nil
	}
	return workouts, nil
}

// ListPublic retrieves public workouts across all users for discovery.
func (r *workoutRepository) ListPublic(ctx context.Context, limit *uint, offset *uint) ([]*domain.Workout, error) {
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
		SELECT id, user_id, title, is_public, created_at, updated_at, deleted_at
		FROM workouts
		WHERE deleted_at IS NULL
			AND is_public = TRUE
		ORDER BY created_at DESC, id DESC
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

	workouts, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.Workout])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if workouts == nil {
		return []*domain.Workout{}, nil
	}
	return workouts, nil
}

// Update modifies an existing workout using partial update (PATCH semantics).
// Only non-nil fields in the patch are updated.
// Only updates workouts that are not soft-deleted (deleted_at IS NULL).
// Returns the updated workout with all fields.
func (r *workoutRepository) Update(ctx context.Context, id uint64, ownerId uint64, patch *domain.WorkoutPatch) (*domain.Workout, error) {
	queryStr := `
		UPDATE workouts
		SET
			title = COALESCE(NULLIF(@title, ''), title),
			is_public = COALESCE(@is_public, is_public)
		WHERE id=@id
			AND user_id=@owner_id
			AND deleted_at IS NULL
		RETURNING id, user_id, title, is_public, created_at, updated_at, deleted_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"title":     patch.Title,
		"is_public": patch.IsPublic,
		"id":        id,
		"owner_id":  ownerId,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	workouts, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Workout])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	if len(workouts) == 0 {
		return nil, r.resolveOwnershipError(ctx, id, ownerId)
	}
	return &workouts[0], nil
}

// Delete performs a soft delete on a workout by setting deleted_at timestamp.
// Returns error if workout not found (no rows affected).
func (r *workoutRepository) Delete(ctx context.Context, id uint64, ownerId uint64) error {
	queryStr := `
		UPDATE workouts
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

func (r *workoutRepository) resolveOwnershipError(ctx context.Context, id uint64, ownerId uint64) error {
	var dbOwnerId uint64
	err := r.querier().QueryRow(
		ctx,
		`SELECT user_id FROM workouts WHERE id=@id AND deleted_at IS NULL`,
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

// Returns workoutRepository with transaction support.
func (r *workoutRepository) WithTx(tx pgx.Tx) domain.WorkoutRepository {
	return &workoutRepository{db: r.db, tx: tx}
}
