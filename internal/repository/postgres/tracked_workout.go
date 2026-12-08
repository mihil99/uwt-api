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

// trackedWorkoutRepository is the PostgreSQL implementation of domain.TrackedWorkoutRepository.
type trackedWorkoutRepository struct {
	db *pgxpool.Pool
	tx pgx.Tx
}

// NewTrackedWorkoutRepository creates a new PostgreSQL-backed tracked workout repository.
func NewTrackedWorkoutRepository(db *pgxpool.Pool) domain.TrackedWorkoutRepository {
	return &trackedWorkoutRepository{
		db: db,
		tx: nil,
	}
}

func (r *trackedWorkoutRepository) querier() interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
} {
	if r.tx != nil {
		return r.tx
	}
	return r.db
}

// Create inserts a new tracked workout.
// When workout_id is provided, the workout must exist, be active, and be owned by user_id.
func (r *trackedWorkoutRepository) Create(ctx context.Context, trackedWorkout *domain.TrackedWorkout) error {
	if trackedWorkout.WorkoutId != nil {
		if err := r.resolveWorkoutOwnershipError(ctx, *trackedWorkout.WorkoutId, trackedWorkout.UserId); err != nil {
			return err
		}
	}

	queryStr := `
		INSERT INTO tracked_workouts (workout_id, user_id, status, as_planned)
		VALUES (@workout_id, @user_id, @status, @as_planned)
		RETURNING id, workout_id, user_id, status, as_planned, created_at, updated_at, deleted_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"workout_id": trackedWorkout.WorkoutId,
		"user_id":    trackedWorkout.UserId,
		"status":     trackedWorkout.Status,
		"as_planned": trackedWorkout.AsPlanned,
	})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	createdTrackedWorkout, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.TrackedWorkout])
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	*trackedWorkout = createdTrackedWorkout
	return nil
}

// GetById retrieves a tracked workout by ID (excluding soft-deleted rows).
func (r *trackedWorkoutRepository) GetById(ctx context.Context, id uint64) (*domain.TrackedWorkout, error) {
	queryStr := `
		SELECT id, workout_id, user_id, status, as_planned, created_at, updated_at, deleted_at
		FROM tracked_workouts
		WHERE id=@id
			AND deleted_at IS NULL
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	trackedWorkout, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.TrackedWorkout])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return &trackedWorkout, nil
}

// List retrieves a paginated list of tracked workouts for a user, optionally filtered by status.
func (r *trackedWorkoutRepository) List(ctx context.Context, userId uint64, status *domain.TrackingStatus, limit *uint, offset *uint) ([]*domain.TrackedWorkout, error) {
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
		SELECT id, workout_id, user_id, status, as_planned, created_at, updated_at, deleted_at
		FROM tracked_workouts
		WHERE user_id=@user_id
			AND deleted_at IS NULL
			AND (@status::tracking_status IS NULL OR status=@status)
		ORDER BY id ASC
		LIMIT @limit
		OFFSET @offset
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"user_id": userId,
		"status":  status,
		"limit":   effectiveLimit,
		"offset":  effectiveOffset,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	trackedWorkouts, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.TrackedWorkout])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if trackedWorkouts == nil {
		return []*domain.TrackedWorkout{}, nil
	}
	return trackedWorkouts, nil
}

// Update modifies a tracked workout owned by ownerId.
func (r *trackedWorkoutRepository) Update(ctx context.Context, id uint64, ownerId uint64, patch *domain.TrackedWorkoutPatch) (*domain.TrackedWorkout, error) {
	queryStr := `
		UPDATE tracked_workouts
		SET
			status = COALESCE(@status, status),
			as_planned = COALESCE(@as_planned, as_planned)
		WHERE id=@id
			AND user_id=@owner_id
			AND deleted_at IS NULL
		RETURNING id, workout_id, user_id, status, as_planned, created_at, updated_at, deleted_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"id":         id,
		"owner_id":   ownerId,
		"status":     patch.Status,
		"as_planned": patch.AsPlanned,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	trackedWorkouts, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.TrackedWorkout])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	if len(trackedWorkouts) == 0 {
		return nil, r.resolveTrackedWorkoutOwnershipError(ctx, id, ownerId)
	}
	return &trackedWorkouts[0], nil
}

// Delete performs a soft delete on a tracked workout owned by ownerId.
func (r *trackedWorkoutRepository) Delete(ctx context.Context, id uint64, ownerId uint64) error {
	queryStr := `
		UPDATE tracked_workouts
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
		return r.resolveTrackedWorkoutOwnershipError(ctx, id, ownerId)
	}
	return nil
}

func (r *trackedWorkoutRepository) resolveTrackedWorkoutOwnershipError(ctx context.Context, id uint64, ownerId uint64) error {
	var dbOwnerId uint64
	err := r.querier().QueryRow(
		ctx,
		`SELECT user_id FROM tracked_workouts WHERE id=@id AND deleted_at IS NULL`,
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

func (r *trackedWorkoutRepository) resolveWorkoutOwnershipError(ctx context.Context, workoutId uint64, ownerId uint64) error {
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

// WithTx returns a transaction-bound repository.
func (r *trackedWorkoutRepository) WithTx(tx pgx.Tx) domain.TrackedWorkoutRepository {
	return &trackedWorkoutRepository{db: r.db, tx: tx}
}
