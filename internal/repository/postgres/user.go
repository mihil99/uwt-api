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
	// If email is provided, insert with auth fields; otherwise use defaults
	var queryStr string
	var args pgx.NamedArgs

	if user.Email != nil {
		queryStr = `
			INSERT INTO users (email, password_hash, auth_type)
			VALUES (@email, @password_hash, @auth_type)
			RETURNING id, email, password_hash, auth_type, created_at, updated_at, deleted_at
		`
		args = pgx.NamedArgs{
			"email":         user.Email,
			"password_hash": user.PasswordHash,
			"auth_type":     user.AuthType,
		}
	} else {
		queryStr = `
			INSERT INTO users DEFAULT VALUES
			RETURNING id, email, password_hash, auth_type, created_at, updated_at, deleted_at
		`
		args = nil
	}

	var rows pgx.Rows
	var err error
	if args != nil {
		rows, err = r.db.Query(ctx, queryStr, args)
	} else {
		rows, err = r.db.Query(ctx, queryStr)
	}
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
		SELECT id, email, password_hash, auth_type, created_at, updated_at, deleted_at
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
		SELECT id, email, password_hash, auth_type, created_at, updated_at, deleted_at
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
	return fmt.Errorf("not implemented")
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
		return fmt.Errorf("no rows affected")
	}
	return nil
}
