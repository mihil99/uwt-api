package postgres

import (
	"context"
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
	if ex.Title == "" {
		return fmt.Errorf("Title not set in exercise struct")
	}
	queryStr := `
			INSERT INTO EXERCISES (user_id, title, description, user_sourced)
			VALUES (@userId, @title, @description, @userSourced)
			RETURNING *
	`

	rows, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"userId":      ex.UserId,
		"title":       ex.Title,
		"description": ex.Description,
		"userSourced": ex.UserSourced,
	})
	if err != nil {
		return err
	}

	createdEx, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
	if err != nil {
		return err
	}
	*ex = createdEx
	return nil
}

func (r *exerciseRepository) GetById(ctx context.Context, id uint) (*domain.Exercise, error) {
	queryStr := `
		SELECT id, user_id, title, description, user_sourced, created_at, updated_at
		FROM EXERCISES
		WHERE id=@id
	`

	rows, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	if err != nil {
		return nil, err
	}

	ex, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
	if err != nil {
		return nil, err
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
		SELECT id, user_id, title, description, user_sourced, created_at, updated_at
		FROM EXERCISES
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

func (r *exerciseRepository) Update(ctx context.Context, id uint, ex *domain.Exercise) error {
	queryStr := `
		UPDATE EXERCISES
		SET
			title = COALESCE(NULLIF(@title, ''), title),
			description = COALESCE(NULLIF(@description, ''), description)
		WHERE id=@id
		RETURNING *
	`

	rows, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"title":       ex.Title,
		"description": ex.Description,
		"id":          id,
	})
	if err != nil {
		return err
	}

	updatedEx, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
	if err != nil {
		return err
	}
	*ex = updatedEx
	return nil
}

func (r *exerciseRepository) Delete(ctx context.Context, id uint) error {
	queryStr := `
		DELETE FROM EXERCISES
		WHERE id=@id
	`

	_, err := r.db.Exec(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	return err
}
