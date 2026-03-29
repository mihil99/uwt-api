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

// setRepository is the PostgreSQL implementation of domain.SetRepository.
type setRepository struct {
	db *pgxpool.Pool
	tx pgx.Tx
}

// NewSetRepository creates a new PostgreSQL-backed set repository.
func NewSetRepository(db *pgxpool.Pool) domain.SetRepository {
	return &setRepository{
		db: db,
		tx: nil,
	}
}

func (r *setRepository) querier() interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
	Exec(context.Context, string, ...any) (pgconn.CommandTag, error)
} {
	if r.tx != nil {
		return r.tx
	}
	return r.db
}

// Create inserts a new set reference row in workout_sets.
func (r *setRepository) Create(ctx context.Context, set *domain.Set) error {
	queryStr := `
		INSERT INTO workout_sets (set_information_id)
		VALUES (@set_information_id)
		RETURNING id, set_information_id, created_at, updated_at, deleted_at
	`
	err := r.querier().QueryRow(ctx, queryStr, pgx.NamedArgs{
		"set_information_id": set.SetInformationId,
	}).Scan(&set.Id, &set.SetInformationId, &set.CreatedAt, &set.UpdatedAt, &set.DeletedAt)
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return nil
}

// GetSetInformationByHash retrieves immutable set information by hash.
func (r *setRepository) GetSetInformationByHash(ctx context.Context, hash string) (*domain.SetInformationRecord, error) {
	queryStr := `
		SELECT id, type, set_information, hash, created_at
		FROM workout_sets_information
		WHERE hash=@hash
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{"hash": hash})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	info, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.SetInformationRecord])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return &info, nil
}

// CreateSetInformation inserts immutable set information row.
func (r *setRepository) CreateSetInformation(ctx context.Context, info *domain.SetInformationRecord) error {
	queryStr := `
		INSERT INTO workout_sets_information (type, hash, set_information)
		VALUES (@type, @hash, @set_information)
		RETURNING id, type, set_information, hash, created_at
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"type":            info.Type,
		"hash":            info.Hash,
		"set_information": info.SetInformation,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return repository.ErrConflict
		}
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	created, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.SetInformationRecord])
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return repository.ErrConflict
		}
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	*info = created
	return nil
}

// GetById retrieves a set by ID with joined set information.
func (r *setRepository) GetById(ctx context.Context, id uint64) (*domain.Set, error) {
	queryStr := `
		SELECT
			s.id,
			s.set_information_id,
			s.created_at,
			s.updated_at,
			s.deleted_at,
			si.type,
			si.set_information,
			si.hash
		FROM workout_sets s
		JOIN workout_sets_information si ON si.id = s.set_information_id
		WHERE s.id=@id
			AND s.deleted_at IS NULL
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	set, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Set])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return &set, nil
}

// List retrieves a paginated list of sets with joined set information.
func (r *setRepository) List(ctx context.Context, limit *uint, offset *uint) ([]*domain.Set, error) {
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
		SELECT
			s.id,
			s.set_information_id,
			s.created_at,
			s.updated_at,
			s.deleted_at,
			si.type,
			si.set_information,
			si.hash
		FROM workout_sets s
		JOIN workout_sets_information si ON si.id = s.set_information_id
		WHERE s.deleted_at IS NULL
		ORDER BY s.id ASC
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

	sets, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.Set])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if sets == nil {
		return []*domain.Set{}, nil
	}
	return sets, nil
}

// Update changes the set_information_id pointer for a set and returns joined data.
func (r *setRepository) Update(ctx context.Context, id uint64, setInformationId uint64) (*domain.Set, error) {
	queryStr := `
		WITH updated AS (
			UPDATE workout_sets
			SET set_information_id=@set_information_id
			WHERE id=@id
				AND deleted_at IS NULL
			RETURNING id, set_information_id, created_at, updated_at, deleted_at
		)
		SELECT
			u.id,
			u.set_information_id,
			u.created_at,
			u.updated_at,
			u.deleted_at,
			si.type,
			si.set_information,
			si.hash
		FROM updated u
		JOIN workout_sets_information si ON si.id = u.set_information_id
	`

	rows, err := r.querier().Query(ctx, queryStr, pgx.NamedArgs{
		"id":                 id,
		"set_information_id": setInformationId,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	set, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Set])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return &set, nil
}

// Delete performs a soft delete on a set.
func (r *setRepository) Delete(ctx context.Context, id uint64) error {
	queryStr := `
		UPDATE workout_sets
		SET deleted_at = NOW()
		WHERE id=@id
			AND deleted_at IS NULL
	`
	cmdTag, err := r.querier().Exec(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// WithTx returns a transaction-bound repository.
func (r *setRepository) WithTx(tx pgx.Tx) domain.SetRepository {
	return &setRepository{db: r.db, tx: tx}
}
