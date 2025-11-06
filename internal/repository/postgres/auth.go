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
			RETURNING id, email, password_hash, auth_type, created_at, updated_at, deleted_at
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

func (r *authRepository) GetPasswordHashAndIdByEmail(ctx context.Context, email string) (*string, *uint64, error) {
	queryStr := `
		SELECT id, password_hash
		FROM users
		WHERE email=@email
			AND deleted_at IS NULL
	`
	var passwordHash *string
	var id *uint64
	err := r.db.QueryRow(ctx, queryStr, pgx.NamedArgs{
		"email": email,
	}).Scan(&id, &passwordHash)
	if err != nil {
		return nil, nil, err
	}
	return passwordHash, id, nil
}

func (r *authRepository) GetUserIdByRefreshTokenHash(ctx context.Context, tokenHash string) (*uint64, error) {
	queryStr := `
		SELECT user_id
		FROM refresh_tokens
		WHERE token_hash=@token_hash
			AND expires_at > NOW()
	`
	var userId *uint64
	err := r.db.QueryRow(ctx, queryStr, pgx.NamedArgs{
		"token_hash": tokenHash,
	}).Scan(&userId)
	if err != nil {
		return nil, err
	}
	return userId, nil
}

func (r *authRepository) DeleteRefreshTokenForUser(ctx context.Context, userId uint64) error {
	queryStr := `
		DELETE FROM refresh_tokens
		WHERE user_id=@user_id
	`
	_, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"user_id": userId,
	})
	if err != nil {
		return err
	}
	return nil
}

func (r *authRepository) StoreRefreshTokenHash(ctx context.Context, userId uint64, token_hash string) error {
	queryStr := `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES (@id, @token_hash, NOW() + INTERVAL '7 days')
	`
	_, err := r.db.Exec(ctx, queryStr, pgx.NamedArgs{
		"id":         userId,
		"token_hash": token_hash,
	})
	return err
}
