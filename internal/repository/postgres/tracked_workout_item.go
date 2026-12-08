// Package postgres provides PostgreSQL repository implementations.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
)

// trackedWorkoutItemRepository is the PostgreSQL implementation of domain.TrackedWorkoutItemRepository.
type trackedWorkoutItemRepository struct {
	db *pgxpool.Pool
	tx pgx.Tx
}

// NewTrackedWorkoutItemRepository creates a new PostgreSQL-backed tracked workout item repository.
func NewTrackedWorkoutItemRepository(db *pgxpool.Pool) domain.TrackedWorkoutItemRepository {
	return &trackedWorkoutItemRepository{
		db: db,
		tx: nil,
	}
}

func (r *trackedWorkoutItemRepository) querier() interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
} {
	if r.tx != nil {
		return r.tx
	}
	return r.db
}

// Create inserts a new tracked workout item.
func (r *trackedWorkoutItemRepository) Create(ctx context.Context, trackedWorkoutItem *domain.TrackedWorkoutItem) error {
	queryStr := `
		INSERT INTO tracked_workout_items (
			tracked_workout_id,
			workout_item_id,
			status,
			as_planned,
			tracking_information
		)
		VALUES (
			@tracked_workout_id,
			@workout_item_id,
			@status,
			@as_planned,
			@tracking_information
		)
		RETURNING
			id,
			tracked_workout_id,
			workout_item_id,
			status,
			as_planned,
			tracking_information,
			created_at,
			updated_at,
			deleted_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"tracked_workout_id":   trackedWorkoutItem.TrackedWorkoutId,
		"workout_item_id":      trackedWorkoutItem.WorkoutItemId,
		"status":               trackedWorkoutItem.Status,
		"as_planned":           trackedWorkoutItem.AsPlanned,
		"tracking_information": trackedWorkoutItem.TrackingInformation,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ForeignKeyViolation {
		return repository.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	createdTrackedWorkoutItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.TrackedWorkoutItem])
	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.ForeignKeyViolation {
			return repository.ErrNotFound
		}
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	*trackedWorkoutItem = createdTrackedWorkoutItem
	return nil
}

// GetById retrieves a tracked workout item by ID (excluding soft-deleted rows).
func (r *trackedWorkoutItemRepository) GetById(ctx context.Context, id uint64) (*domain.TrackedWorkoutItem, error) {
	queryStr := `
		SELECT
			id,
			tracked_workout_id,
			workout_item_id,
			status,
			as_planned,
			tracking_information,
			created_at,
			updated_at,
			deleted_at
		FROM tracked_workout_items
		WHERE id=@id
			AND deleted_at IS NULL
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{"id": id})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	trackedWorkoutItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.TrackedWorkoutItem])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return &trackedWorkoutItem, nil
}

// List retrieves a paginated list of tracked workout items.
func (r *trackedWorkoutItemRepository) List(ctx context.Context, limit *uint, offset *uint) ([]*domain.TrackedWorkoutItem, error) {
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
			tracked_workout_id,
			workout_item_id,
			status,
			as_planned,
			tracking_information,
			created_at,
			updated_at,
			deleted_at
		FROM tracked_workout_items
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

	items, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.TrackedWorkoutItem])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if items == nil {
		return []*domain.TrackedWorkoutItem{}, nil
	}
	return items, nil
}

// ListByTrackedWorkoutId retrieves tracked workout items for one tracked workout.
func (r *trackedWorkoutItemRepository) ListByTrackedWorkoutId(ctx context.Context, trackedWorkoutId uint64, limit *uint, offset *uint) ([]*domain.TrackedWorkoutItem, error) {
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
			tracked_workout_id,
			workout_item_id,
			status,
			as_planned,
			tracking_information,
			created_at,
			updated_at,
			deleted_at
		FROM tracked_workout_items
		WHERE tracked_workout_id=@tracked_workout_id
			AND deleted_at IS NULL
		ORDER BY id ASC
		LIMIT @limit
		OFFSET @offset
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"tracked_workout_id": trackedWorkoutId,
		"limit":              effectiveLimit,
		"offset":             effectiveOffset,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	items, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.TrackedWorkoutItem])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if items == nil {
		return []*domain.TrackedWorkoutItem{}, nil
	}
	return items, nil
}

// Update modifies a tracked workout item.
func (r *trackedWorkoutItemRepository) Update(ctx context.Context, id uint64, patch *domain.TrackedWorkoutItemPatch) (*domain.TrackedWorkoutItem, error) {
	queryStr := `
		UPDATE tracked_workout_items
		SET
			status = COALESCE(@status, status),
			as_planned = COALESCE(@as_planned, as_planned),
			tracking_information = COALESCE(@tracking_information, tracking_information)
		WHERE id=@id
			AND deleted_at IS NULL
		RETURNING
			id,
			tracked_workout_id,
			workout_item_id,
			status,
			as_planned,
			tracking_information,
			created_at,
			updated_at,
			deleted_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"id":                   id,
		"status":               patch.Status,
		"as_planned":           patch.AsPlanned,
		"tracking_information": patch.TrackingInformation,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	updatedTrackedWorkoutItem, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.TrackedWorkoutItem])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return &updatedTrackedWorkoutItem, nil
}

// Delete performs a soft delete on a tracked workout item.
func (r *trackedWorkoutItemRepository) Delete(ctx context.Context, id uint64) error {
	queryStr := `
		UPDATE tracked_workout_items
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

// WithTx returns a transaction-bound repository.
func (r *trackedWorkoutItemRepository) WithTx(tx pgx.Tx) domain.TrackedWorkoutItemRepository {
	return &trackedWorkoutItemRepository{db: r.db, tx: tx}
}
