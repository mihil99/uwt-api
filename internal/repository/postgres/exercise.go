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
	return nil, nil
}
func (r *exerciseRepository) List(ctx context.Context) ([]domain.Exercise, error) {
	return nil, nil
}

func (r *exerciseRepository) Update(ctx context.Context, exercise *domain.Exercise) error {
	return nil
}

func (r *exerciseRepository) Delete(ctx context.Context, id uint) error {
	return nil
}
