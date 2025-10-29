package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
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

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	queryStr := `
		INSERT INTO users DEFAULT VALUES
		RETURNING id, created_at, updated_at, deleted_at
	`

	rows, err := r.db.Query(ctx, queryStr)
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

func (r *userRepository) GetById(ctx context.Context, id uint64) (*domain.User, error) {
	queryStr := `
		SELECT id, created_at, updated_at, deleted_at
		FROM users
		WHERE id=@id
			AND deleted_at IS NULL
	`

	rows, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	if err != nil {
		return nil, err
	}

	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) List(ctx context.Context, limit *uint, offset *uint) ([]domain.User, error) {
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
		SELECT id, created_at, updated_at, deleted_at
		FROM users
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

	users, err := pgx.CollectRows(rows, pgx.RowToStructByName[domain.User])
	if err != nil {
		return nil, err
	}

	if users == nil {
		return []domain.User{}, nil
	}
	return users, nil
}

func (r *userRepository) Update(ctx context.Context, id uint64, ex *domain.User) error {
	return fmt.Errorf("Not implemented")
}

func (r *userRepository) Delete(ctx context.Context, id uint64) error {
	queryStr := `
		UPDATE users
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
	return nil
}
