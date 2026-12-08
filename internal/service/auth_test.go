package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/alexedwards/argon2id"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/platform/logging"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/mihil99/uwt-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeAuthRepository struct {
	passwordHash *string
	userID       *uint64
	getErr       error
}

func (f *fakeAuthRepository) GetPasswordHashAndIdByEmail(ctx context.Context, email string) (*string, *uint64, error) {
	return f.passwordHash, f.userID, f.getErr
}

func (f *fakeAuthRepository) StoreRefreshTokenHash(ctx context.Context, userId uint64, tokenHash string) error {
	return nil
}

func (f *fakeAuthRepository) GetUserIdAndRefreshTokenIdByRefreshTokenHash(ctx context.Context, tokenHash string) (*uint64, *uint64, error) {
	return nil, nil, errors.New("not implemented")
}

func (f *fakeAuthRepository) DeleteRefreshTokenById(ctx context.Context, refreshTokeId uint64) error {
	return nil
}

func (f *fakeAuthRepository) DeleteRefreshTokenByUserId(ctx context.Context, userId uint64) error {
	return nil
}

type fakeUserRepository struct {
	createErr error
}

func (f *fakeUserRepository) Create(ctx context.Context, user *domain.User) error {
	return f.createErr
}

func (f *fakeUserRepository) GetById(ctx context.Context, id uint64) (*domain.User, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeUserRepository) List(ctx context.Context, limit *uint, offset *uint) ([]*domain.User, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeUserRepository) Update(ctx context.Context, id uint64, patch *domain.UserPatch) (*domain.User, error) {
	return nil, errors.New("not implemented")
}

func (f *fakeUserRepository) Delete(ctx context.Context, id uint64) error {
	return nil
}

func TestAuthServiceLogin_InvalidCredentials(t *testing.T) {
	ctx := context.Background()
	logger := logging.NewDiscard()

	t.Run("returns UnauthorizedError for non-existent email", func(t *testing.T) {
		authRepo := &fakeAuthRepository{
			getErr: repository.ErrNotFound,
		}
		userRepo := &fakeUserRepository{}
		svc := service.NewAuthService(authRepo, userRepo, logger)

		response, err := svc.Login(ctx, &domain.UserLogin{
			Email:    "missing@example.com",
			Password: "password123",
		})

		assert.Nil(t, response)
		require.Error(t, err)
		var unauthorizedErr *domain.UnauthorizedError
		assert.True(t, errors.As(err, &unauthorizedErr))
		assert.Equal(t, "Invalid credentials", unauthorizedErr.Message)
	})

	t.Run("returns UnauthorizedError for wrong password", func(t *testing.T) {
		hashedPassword, err := argon2id.CreateHash("correct-password", argon2id.DefaultParams)
		require.NoError(t, err)

		userID := uint64(42)
		authRepo := &fakeAuthRepository{
			passwordHash: &hashedPassword,
			userID:       &userID,
		}
		userRepo := &fakeUserRepository{}
		svc := service.NewAuthService(authRepo, userRepo, logger)

		response, err := svc.Login(ctx, &domain.UserLogin{
			Email:    "user@example.com",
			Password: "wrong-password",
		})

		assert.Nil(t, response)
		require.Error(t, err)
		var unauthorizedErr *domain.UnauthorizedError
		assert.True(t, errors.As(err, &unauthorizedErr))
		assert.Equal(t, "Invalid credentials", unauthorizedErr.Message)
	})
}

func TestAuthServiceLogin_RepositoryError(t *testing.T) {
	ctx := context.Background()
	logger := logging.NewDiscard()

	authRepo := &fakeAuthRepository{
		getErr: repository.ErrDatabase,
	}
	userRepo := &fakeUserRepository{}
	svc := service.NewAuthService(authRepo, userRepo, logger)

	response, err := svc.Login(ctx, &domain.UserLogin{
		Email:    "user@example.com",
		Password: "password123",
	})

	assert.Nil(t, response)
	require.Error(t, err)
	var internalErr *domain.InternalServerError
	assert.True(t, errors.As(err, &internalErr))
	assert.Equal(t, "Login failed", internalErr.Message)
}

func TestAuthServiceRegister_DuplicateEmail(t *testing.T) {
	ctx := context.Background()
	logger := logging.NewDiscard()
	authRepo := &fakeAuthRepository{}
	userRepo := &fakeUserRepository{createErr: repository.ErrConflict}
	svc := service.NewAuthService(authRepo, userRepo, logger)

	response, err := svc.Register(ctx, &domain.UserCreate{
		Email:    "existing@example.com",
		Password: "password123",
	})

	assert.Nil(t, response)
	require.Error(t, err)
	var conflictErr *domain.ConflictError
	assert.True(t, errors.As(err, &conflictErr))
	assert.Equal(t, "email", conflictErr.Resource)
}
