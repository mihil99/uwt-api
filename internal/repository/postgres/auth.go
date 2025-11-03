package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/domain"
)

type authRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) domain.AuthRepository {
	return &authRepository{
		db: db,
	}
}

func (r *authRepository) CreateUser(ctx context.Context, user *domain.User) error {
	queryStr := `
			INSERT INTO users (email, password_hash, auth_type)
			VALUES (@email, @password_hash, @auth_type)
			RETURNING id, email, password_hash, created_at, updated_at, deleted_at
	`

	rows, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"email":         user.Email,
		"password_hash": user.PasswordHash,
		"auth_type":     user.AuthType,
	})
	if err != nil {
		return err
	}

	createdUser, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
	if err != nil {
		return err
	}
	*user = createdUser
	return nil
}
