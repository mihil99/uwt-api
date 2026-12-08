package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
)

// userRepository is the PostgreSQL implementation of domain.UserRepository.
type userRepository struct {
	db *pgxpool.Pool
}

// NewUserRepository creates a new PostgreSQL-backed user repository.
func NewUserRepository(db *pgxpool.Pool) domain.UserRepository {
	return &userRepository{
		db: db,
	}
}

// Create inserts a new user into the database.
// If user.Email is nil, creates a minimal user with default values.
// If user.Email is provided, inserts with email, password_hash, and auth_type.
// Mutates the user pointer to populate id and timestamps from the database.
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
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return fmt.Errorf("%w: %v", repository.ErrConflict, err)
	}
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	createdUser, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return fmt.Errorf("%w: %v", repository.ErrConflict, err)
		}
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	*user = createdUser
	return nil
}

// GetById retrieves a user by their ID.
// Only returns users that are not soft-deleted (deleted_at IS NULL).
// Returns error if user not found.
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
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return &user, nil
}

// List retrieves a paginated list of users.
// Limit defaults to 50 if nil, offset defaults to 0 if nil.
// Only returns users that are not soft-deleted (deleted_at IS NULL).
// Results are ordered by id ascending.
// Returns empty slice if no users found.
func (r *userRepository) List(ctx context.Context, limit *uint, offset *uint) ([]*domain.User, error) {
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
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	users, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[domain.User])
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	if users == nil {
		return []*domain.User{}, nil
	}
	return users, nil
}

// Update modifies an existing user's data.
// Currently not implemented.
func (r *userRepository) Update(ctx context.Context, id uint64, patch *domain.UserPatch) (*domain.User, error) {
	queryStr := `
		UPDATE users
		SET
			email = COALESCE(@email, email),
			password_hash = COALESCE(@password_hash, password_hash),
			auth_type = COALESCE(@auth_type, auth_type)
		WHERE id=@id
			AND deleted_at IS NULL
		RETURNING id, email, password_hash, auth_type, created_at, updated_at, deleted_at
	`

	rows, err := r.db.Query(ctx, queryStr, pgx.NamedArgs{
		"email":         patch.Email,
		"password_hash": patch.PasswordHash,
		"auth_type":     patch.AuthType,
		"id":            id,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return nil, fmt.Errorf("%w: %v", repository.ErrConflict, err)
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}

	updatedUser, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return nil, fmt.Errorf("%w: %v", repository.ErrConflict, err)
		}
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, repository.ErrNotFound
		}
		return nil, fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	return &updatedUser, nil
}

// Delete performs a soft delete on a user by setting their deleted_at timestamp.
// Returns error if user not found (no rows affected).
func (r *userRepository) Delete(ctx context.Context, id uint64) error {
	queryStr := `
		UPDATE users
		SET deleted_at = NOW()
		WHERE id=@id
			AND deleted_at IS NULL
	`
	cmdTag, err := r.db.Exec(ctx, queryStr, pgx.NamedArgs{
		"id": id,
	})
	if err != nil {
		return fmt.Errorf("%w: %v", repository.ErrDatabase, err)
	}
	if cmdTag.RowsAffected() == 0 {
		return repository.ErrNotFound
	}
	return nil
}
