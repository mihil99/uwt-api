package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
)

// authRepository is the PostgreSQL implementation of domain.AuthRepository.
type authRepository struct {
	db *pgxpool.Pool
}

// NewAuthRepository creates a new PostgreSQL-backed auth repository.
func NewAuthRepository(db *pgxpool.Pool) domain.AuthRepository {
	return &authRepository{
		db: db,
	}
}

// GetPasswordHashAndIdByEmail retrieves the password hash and user ID for a given email.
// Only returns data for non-deleted users (deleted_at IS NULL).
// Returns error if user not found.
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
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return passwordHash, id, nil
}

// GetUserIdByRefreshTokenHash retrieves the user ID associated with a refresh token hash.
// Only returns valid (non-expired) tokens by checking expires_at > NOW().
// Returns error if token not found or expired.
func (r *authRepository) GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx context.Context, tokenHash string) (*uint64, *uint64, error) {
	queryStr := `
		SELECT user_id, id
		FROM refresh_tokens
		WHERE token_hash=@token_hash
			AND expires_at > NOW()
	`
	var userId *uint64
	var refreshTokenId *uint64
	err := r.db.QueryRow(ctx, queryStr, pgx.NamedArgs{
		"token_hash": tokenHash,
	}).Scan(&userId, &refreshTokenId)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, repository.ErrNotFound
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return userId, refreshTokenId, nil
}

// DeleteRefreshTokenById removes all refresh tokens for a given user.
// Used during logout to invalidate all sessions for a user.
func (r *authRepository) DeleteRefreshTokenById(ctx context.Context, refreshTokenId uint64) error {
	queryStr := `
		DELETE FROM refresh_tokens
		WHERE id=@refresh_token_id
	`
	cmdTag, err := r.db.Exec(ctx, queryStr, pgx.NamedArgs{
		"refresh_token_id": refreshTokenId,
	})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

func (r *authRepository) DeleteRefreshTokenByUserId(ctx context.Context, userId uint64) error {
	queryStr := `
		DELETE FROM refresh_tokens
		WHERE user_id=@user_id
	`
	cmdTag, err := r.db.Exec(ctx, queryStr, pgx.NamedArgs{
		"user_id": userId,
	})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}

// StoreRefreshTokenHash stores a hashed refresh token for a user.
// Token hash is SHA-256 encoded and expires after 7 days.
func (r *authRepository) StoreRefreshTokenHash(ctx context.Context, userId uint64, tokenHash string) error {
	queryStr := `
		INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		VALUES (@id, @token_hash, NOW() + INTERVAL '7 days')
	`
	cmdTag, err := r.db.Exec(ctx, queryStr, pgx.NamedArgs{
		"id":         userId,
		"token_hash": tokenHash,
	})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf("%w: failed to store refresh token", repository.ErrDatabase)
	}
	return nil
}
