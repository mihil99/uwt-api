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
func (r *exerciseRepository) List(ctx context.Context, size *uint, offset *uint) ([]domain.Exercise, error) {
	return nil, nil
}

func (r *exerciseRepository) Update(ctx context.Context, exercise *domain.Exercise) error {
	return nil
}

func (r *exerciseRepository) Delete(ctx context.Context, id uint) error {
	return nil
}
