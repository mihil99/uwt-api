package postgres

import (
	"context"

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

func (r *exerciseRepository) Create(ctx context.Context, exercise *domain.Exercise) error {
	queryStr := `
			INSERT INTO EXERCISES (userId, title, description, userSourced)
			VALUES ($1, $2, $3, $4)
			RETURNING id, createdAt, updatedAt
	`

	err := r.db.QueryRow(ctx, queryStr,
		exercise.UserId,
		exercise.Title,
		exercise.Description,
		exercise.UserSourced,
	).Scan(
		&exercise.Id,
		&exercise.CreatedAt,
		&exercise.UpdatedAt,
	)

	return err
}

func (r *exerciseRepository) GetById(ctx context.Context, id uint) (*domain.Exercise, error) {
	queryStr := `
		SELECT id, userId, title, description, userSourced, createdAt, updatedAt
		FROM EXERCISES
		WHERE id=$1
	`

	var result domain.Exercise
	err := r.db.QueryRow(ctx, queryStr,
		id,
	).Scan(
		&result.Id,
		&result.UserId,
		&result.Title,
		&result.Description,
		&result.UserSourced,
		&result.CreatedAt,
		&result.UpdatedAt,
	)

	return &result, err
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
		SELECT id, userId, title, description, userSourced, createdAt, updatedAt
		FROM EXERCISES
		ORDER BY id ASC
		LIMIT $1
		OFFSET $2
	`

	results, err := r.db.Query(ctx, queryStr, effectiveLimit, effectiveOffset)
	if err != nil {
		return nil, err
	}

	exercises := make([]domain.Exercise, 0, effectiveLimit)
	for results.Next() {
		var ex domain.Exercise
		err := results.Scan(
			&ex.Id,
			&ex.UserId,
			&ex.Title,
			&ex.Description,
			&ex.UserSourced,
			&ex.CreatedAt,
			&ex.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		exercises = append(exercises, ex)
	}

	if err = results.Err(); err != nil {
		return nil, err
	}

	return exercises, nil
}

func (r *exerciseRepository) Update(ctx context.Context, id uint, ex *domain.Exercise) error {
	queryStr := `
		UPDATE EXERCISES
		SET
			title = COALESCE(NULLIF($1, ''), title),
			description = COALESCE(NULLIF($2, ''), description)
		WHERE id=$3
		RETURNING id, userId, title, description, userSourced, createdAt, updatedAt
	`

	err := r.db.QueryRow(ctx, queryStr,
		ex.Title,
		ex.Description,
		id,
	).Scan(
		&ex.Id,
		&ex.UserId,
		&ex.Title,
		&ex.Description,
		&ex.UserSourced,
		&ex.CreatedAt,
		&ex.UpdatedAt,
	)
	return err
}

func (r *exerciseRepository) Delete(ctx context.Context, id uint) error {
	queryStr := `
		DELETE FROM EXERCISES
		WHERE id=$1
	`

	_, err := r.db.Exec(ctx, queryStr, id)
	return err
}
