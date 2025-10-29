package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/domain"
)

type exerciseRepository struct {
	db *pgxpool.Pool
}

func NewExerciseRepository(db *pgxpool.Pool) domain.ExerciseRepository {
	return &exerciseRepository{
		db: db,
	}
}

func (r *exerciseRepository) Create(ctx context.Context, ex *domain.Exercise) error {
	queryStr := `
			INSERT INTO exercises (user_id, title, description, is_public)
			VALUES (@userId, @title, @description, @is_public)
			RETURNING id, user_id, title, description, is_public, created_at, updated_at, deleted_at
	`

	rows, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"userId":      ex.UserId,
		"title":       ex.Title,
		"description": ex.Description,
		"is_public":   ex.IsPublic,
	})
	if err != nil {
		return err
	}

	createdEx, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
	if err != nil {
		return err
	}
	fmt.Printf(" create %v\n", createdEx)
	marshalled, _ := json.Marshal(createdEx)
	fmt.Printf(" marshalled %s\n", marshalled)
	unmarshalled, _ := json.Marshal(createdEx)
	fmt.Printf(" unmarshalled %s\n", unmarshalled)
	*ex = createdEx
	return nil
}

func (r *exerciseRepository) GetById(ctx context.Context, id uint64) (*domain.Exercise, error) {
	queryStr := `
		SELECT id, user_id, title, description, is_public, created_at, updated_at, deleted_at
		FROM exercises
		WHERE id=@id
			AND deleted_at IS NULL
	`

	rows, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	if err != nil {
		return nil, err
	}

	ex, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, &domain.NotFoundError{EntityType: "Exercise", Id: id}
		}
		return nil, fmt.Errorf("Failed to get user %d: %w", id, err)
	}

	return &ex, nil
}

func (r *exerciseRepository) List(ctx context.Context, limit *uint, offset *uint) ([]domain.Exercise, error) {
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
		SELECT id, user_id, title, description, is_public, created_at, updated_at, deleted_at
		FROM exercises
		WHERE deleted_at IS NULL
		ORDER BY id ASC
		LIMIT @limit
		OFFSET @offset
	`

	rows, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"limit":  effectiveLimit,
		"offset": effectiveOffset,
	})
	if err != nil {
		return nil, err
	}

	exercises, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.Exercise])
	if err != nil {
		return nil, err
	}

	if exercises == nil {
		return []domain.Exercise{}, nil
	}
	return exercises, nil
}

func (r *exerciseRepository) Update(ctx context.Context, id uint64, exUpdate *domain.ExerciseUpdate) (*domain.Exercise, error) {
	queryStr := `
		UPDATE exercises
		SET
			title = COALESCE(NULLIF(@title, ''), title),
			description = COALESCE(@description, description),
			is_public = COALESCE(@is_public, is_public)
		WHERE id=@id
			AND deleted_at IS NULL
		RETURNING id, user_id, title, description, is_public, created_at, updated_at, deleted_at
	`

	rows, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"title":       exUpdate.Title,
		"description": exUpdate.Description,
		"is_public":   exUpdate.IsPublic,
		"id":          id,
	})
	if err != nil {
		return nil, err
	}

	updatedEx, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
	if err != nil {
		return nil, err
	}
	return &updatedEx, nil
}

func (r *exerciseRepository) Delete(ctx context.Context, id uint64) error {
	queryStr := `
		UPDATE exercises
		SET deleted_at = NOW()
		WHERE id=@id
	`
	cmdTag, err := r.db.Exec(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	if err != nil {
		return err
	}
	if cmdTag.RowsAffected() != 1 {
		return fmt.Errorf("No rows affected")
	}
	return err
}
