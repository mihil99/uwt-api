package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/domain"
)

type userRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) domain.UserRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) Create(ctx context.Context, ex *domain.User) error {
	return fmt.Errorf("Not implemented")
}

func (r *userRepository) GetById(ctx context.Context, id uint) (*domain.User, error) {
	return nil, fmt.Errorf("Not implemented")
}

func (r *userRepository) List(ctx context.Context, limit *uint, offset *uint) ([]domain.User, error) {
	return nil, fmt.Errorf("Not implemented")
}

func (r *userRepository) Update(ctx context.Context, id uint, ex *domain.User) error {
	return fmt.Errorf("Not implemented")
}

func (r *userRepository) Delete(ctx context.Context, id uint) error {
	return fmt.Errorf("Not implemented")
}
