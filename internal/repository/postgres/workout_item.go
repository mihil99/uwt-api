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

// workoutItemRepository is the PostgreSQL implementation of domain.WorkoutItemRepository.
type workoutItemRepository struct {
	db *pgxpool.Pool
	tx pgx.Tx
}

// NewWorkoutItemRepository creates a new PostgreSQL-backed workout item repository.
func NewWorkoutItemRepository(db *pgxpool.Pool) domain.WorkoutItemRepository {
	return &workoutItemRepository{
		db: db,
		tx: nil,
	}
}

func (r *workoutItemRepository) querier() interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
} {
	if r.tx != nil {
		return r.tx
	}
	return r.db
}

// Create inserts a new workout item owned by the authenticated user.
func (r *workoutItemRepository) Create(ctx context.Context, ownerId uint64, workoutItem *domain.WorkoutItem) error {
	if err := r.resolveWorkoutOwnershipError(ctx, workoutItem.WorkoutId, ownerId); err != nil {
		return err
	}
	if err := r.ensureReferencesExist(ctx, workoutItem.Exercise1Id, workoutItem.Exercise2Id, workoutItem.Exercise3Id, workoutItem.SetsId); err != nil {
		return err
	}

	queryStr := `
		INSERT INTO workout_items (
			workout_id,
			exercise1_id,
			exercise2_id,
			exercise3_id,
			order_index,
			sets_id
		)
		VALUES (
			@workout_id,
			@exercise1_id,
			@exercise2_id,
			@exercise3_id,
			@order_index,
			@sets_id
		)
		RETURNING
			id,
			workout_id,
			exercise1_id,
			exercise2_id,
			exercise3_id,
			order_index,
			sets_id,
			created_at,
			updated_at,
			deleted_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"workout_id":   workoutItem.WorkoutId,
		"exercise1_id": workoutItem.Exercise1Id,
		"exercise2_id": workoutItem.Exercise2Id,
		"exercise3_id": workoutItem.Exercise3Id,
		"order_index":  workoutItem.OrderIndex,
		"sets_id":      workoutItem.SetsId,
	})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	createdWorkoutItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.WorkoutItem])
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	*workoutItem = createdWorkoutItem
	return nil
}

// GetById retrieves a workout item by id when owned by the authenticated user.
func (r *workoutItemRepository) GetById(ctx context.Context, ownerId uint64, id uint64) (*domain.WorkoutItem, error) {
	queryStr := `
		SELECT
			wi.id,
			wi.workout_id,
			wi.exercise1_id,
			wi.exercise2_id,
			wi.exercise3_id,
			wi.order_index,
			wi.sets_id,
			wi.created_at,
			wi.updated_at,
			wi.deleted_at
		FROM workout_items wi
		JOIN workouts w ON w.id = wi.workout_id
		WHERE wi.id=@id
			AND wi.deleted_at IS NULL
			AND w.deleted_at IS NULL
			AND w.user_id=@owner_id
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"id":       id,
		"owner_id": ownerId,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	workoutItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.WorkoutItem])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, r.resolveWorkoutItemOwnershipError(ctx, ownerId, id)
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	return &workoutItem, nil
}

// ListByWorkoutId retrieves workout items for a workout owned by the authenticated user.
func (r *workoutItemRepository) ListByWorkoutId(ctx context.Context, ownerId uint64, workoutId uint64, limit *uint, offset *uint) ([]*domain.WorkoutItem, error) {
	if err := r.resolveWorkoutReadAccessError(ctx, workoutId, ownerId); err != nil {
		return nil, err
	}

	var effectiveLimit uint
	var effectiveOffset uint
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
		SELECT
			id,
			workout_id,
			exercise1_id,
			exercise2_id,
			exercise3_id,
			order_index,
			sets_id,
			created_at,
			updated_at,
			deleted_at
		FROM workout_items
		WHERE workout_id=@workout_id
			AND deleted_at IS NULL
		ORDER BY order_index ASC, id ASC
		LIMIT @limit
		OFFSET @offset
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"workout_id": workoutId,
		"limit":      effectiveLimit,
		"offset":     effectiveOffset,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	workoutItems, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.WorkoutItem])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if workoutItems == nil {
		return []*domain.WorkoutItem{}, nil
	}
	return workoutItems, nil
}

// Update modifies a workout item when owned by the authenticated user.
func (r *workoutItemRepository) Update(ctx context.Context, ownerId uint64, id uint64, patch *domain.WorkoutItemPatch) (*domain.WorkoutItem, error) {
	currentWorkoutItem, err := r.GetById(ctx, ownerId, id)
	if err != nil {
		return nil, err
	}

	nextExercise1Id := currentWorkoutItem.Exercise1Id
	if patch.Exercise1Id != nil {
		nextExercise1Id = *patch.Exercise1Id
	}
	nextExercise2Id := currentWorkoutItem.Exercise2Id
	if patch.Exercise2Id != nil {
		nextExercise2Id = patch.Exercise2Id
	}
	nextExercise3Id := currentWorkoutItem.Exercise3Id
	if patch.Exercise3Id != nil {
		nextExercise3Id = patch.Exercise3Id
	}
	nextSetsId := currentWorkoutItem.SetsId
	if patch.SetsId != nil {
		nextSetsId = *patch.SetsId
	}

	if err := r.ensureReferencesExist(ctx, nextExercise1Id, nextExercise2Id, nextExercise3Id, nextSetsId); err != nil {
		return nil, err
	}

	queryStr := `
		UPDATE workout_items
		SET
			exercise1_id = COALESCE(@exercise1_id, exercise1_id),
			exercise2_id = COALESCE(@exercise2_id, exercise2_id),
			exercise3_id = COALESCE(@exercise3_id, exercise3_id),
			order_index = COALESCE(@order_index, order_index),
			sets_id = COALESCE(@sets_id, sets_id)
		WHERE id=@id
			AND deleted_at IS NULL
		RETURNING
			id,
			workout_id,
			exercise1_id,
			exercise2_id,
			exercise3_id,
			order_index,
			sets_id,
			created_at,
			updated_at,
			deleted_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"id":           id,
		"exercise1_id": patch.Exercise1Id,
		"exercise2_id": patch.Exercise2Id,
		"exercise3_id": patch.Exercise3Id,
		"order_index":  patch.OrderIndex,
		"sets_id":      patch.SetsId,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	updatedWorkoutItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.WorkoutItem])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	return &updatedWorkoutItem, nil
}

// Delete performs a soft delete on a workout item owned by the authenticated user.
func (r *workoutItemRepository) Delete(ctx context.Context, ownerId uint64, id uint64) error {
	if err := r.resolveWorkoutItemOwnershipError(ctx, ownerId, id); err != nil {
		return err
	}

	queryStr := `
		UPDATE workout_items
		SET deleted_at = NOW()
		WHERE id=@id
			AND deleted_at IS NULL
	`
	cmdTag, err := r.querier().Exec(ctx, queryStr, pgx.NamedArgs{"id": id})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *workoutItemRepository) resolveWorkoutOwnershipError(ctx context.Context, workoutId uint64, ownerId uint64) error {
	var dbOwnerId uint64
	err := r.querier().QueryRow(
		ctx,
		`SELECT user_id FROM workouts WHERE id=@id AND deleted_at IS NULL`,
		pgx.NamedArgs{"id": workoutId},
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
	return nil
}

func (r *workoutItemRepository) resolveWorkoutReadAccessError(ctx context.Context, workoutId uint64, ownerId uint64) error {
	var dbOwnerId uint64
	var isPublic bool
	err := r.querier().QueryRow(
		ctx,
		`SELECT user_id, is_public FROM workouts WHERE id=@id AND deleted_at IS NULL`,
		pgx.NamedArgs{"id": workoutId},
	).Scan(&dbOwnerId, &isPublic)
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if dbOwnerId != ownerId && !isPublic {
		return repository.ErrForbidden
	}
	return nil
}

func (r *workoutItemRepository) resolveWorkoutItemOwnershipError(ctx context.Context, ownerId uint64, workoutItemId uint64) error {
	var dbOwnerId uint64
	err := r.querier().QueryRow(
		ctx,
		`
		SELECT w.user_id
		FROM workout_items wi
		JOIN workouts w ON w.id = wi.workout_id
		WHERE wi.id=@id
			AND wi.deleted_at IS NULL
			AND w.deleted_at IS NULL
		`,
		pgx.NamedArgs{"id": workoutItemId},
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
	return nil
}

func (r *workoutItemRepository) ensureReferencesExist(ctx context.Context, exercise1Id uint64, exercise2Id *uint64, exercise3Id *uint64, setsId uint64) error {
	queryStr := `
		SELECT
			EXISTS(SELECT 1 FROM exercises WHERE id=@exercise1_id AND deleted_at IS NULL) AS exercise1_exists,
			CASE
				WHEN @exercise2_id::bigint IS NULL THEN TRUE
				ELSE EXISTS(SELECT 1 FROM exercises WHERE id=@exercise2_id AND deleted_at IS NULL)
			END AS exercise2_exists,
			CASE
				WHEN @exercise3_id::bigint IS NULL THEN TRUE
				ELSE EXISTS(SELECT 1 FROM exercises WHERE id=@exercise3_id AND deleted_at IS NULL)
			END AS exercise3_exists,
			EXISTS(SELECT 1 FROM workout_sets WHERE id=@sets_id AND deleted_at IS NULL) AS sets_exists
	`

	var exercise1Exists bool
	var exercise2Exists bool
	var exercise3Exists bool
	var setsExists bool
	err := r.querier().QueryRow(ctx, queryStr, pgx.NamedArgs{
		"exercise1_id": exercise1Id,
		"exercise2_id": exercise2Id,
		"exercise3_id": exercise3Id,
		"sets_id":      setsId,
	}).Scan(&exercise1Exists, &exercise2Exists, &exercise3Exists, &setsExists)
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	if !exercise1Exists || !exercise2Exists || !exercise3Exists || !setsExists {
		return repository.ErrNotFound
	}

	return nil
}

// WithTx returns a transaction-bound repository.
func (r *workoutItemRepository) WithTx(tx pgx.Tx) domain.WorkoutItemRepository {
	return &workoutItemRepository{db: r.db, tx: tx}
}
