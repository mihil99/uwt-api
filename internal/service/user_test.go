package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/platform/logging"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/mihil99/uwt-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeProfileUserRepository struct {
	user      *domain.User
	users     []*domain.User
	createErr error
	updateErr error
	deleteErr error
}

func (f *fakeProfileUserRepository) Create(ctx context.Context, user *domain.User) error {
	if f.createErr != nil {
		return f.createErr
	}
	user.Id = 7
	user.CreatedAt = time.Now()
	user.UpdatedAt = user.CreatedAt
	f.user = user
	return nil
}

func (f *fakeProfileUserRepository) GetById(ctx context.Context, id uint64) (*domain.User, error) {
	if f.user == nil {
		return nil, repository.ErrNotFound
	}
	return f.user, nil
}

func (f *fakeProfileUserRepository) List(ctx context.Context, limit *uint, offset *uint) ([]*domain.User, error) {
	if f.users != nil {
		return f.users, nil
	}
	if f.user != nil {
		return []*domain.User{f.user}, nil
	}
	return []*domain.User{}, nil
}

func (f *fakeProfileUserRepository) Update(ctx context.Context, id uint64, patch *domain.UserPatch) (*domain.User, error) {
	if f.updateErr != nil {
		return nil, f.updateErr
	}
	if f.user == nil {
		return nil, repository.ErrNotFound
	}
	if patch.Email != nil {
		f.user.Email = patch.Email
	}
	if patch.PasswordHash != nil {
		f.user.PasswordHash = patch.PasswordHash
	}
	f.user.UpdatedAt = time.Now()
	return f.user, nil
}

func (f *fakeProfileUserRepository) Delete(ctx context.Context, id uint64) error {
	if f.deleteErr != nil {
		return f.deleteErr
	}
	if f.user == nil {
		return repository.ErrNotFound
	}
	return nil
}

func TestUserService_CreateSanitizesResponse(t *testing.T) {
	logger := logging.NewDiscard()
	repo := &fakeProfileUserRepository{}
	svc := service.NewUserService(repo, logger)

	response, err := svc.Create(context.Background(), &domain.UserCreate{
		Email:    "  USER@example.com ",
		Password: "password123",
	})

	require.NoError(t, err)
	require.NotNil(t, response)
	assert.Equal(t, domain.Id(7), response.Id)
	require.NotNil(t, response.Email)
	assert.Equal(t, "user@example.com", *response.Email)
	assert.Nil(t, repo.user.DeletedAt)
	require.NotNil(t, repo.user.PasswordHash)
	assert.NotEqual(t, "password123", *repo.user.PasswordHash)
}

func TestUserService_CreateDuplicateEmailReturnsConflict(t *testing.T) {
	logger := logging.NewDiscard()
	repo := &fakeProfileUserRepository{createErr: repository.ErrConflict}
	svc := service.NewUserService(repo, logger)

	response, err := svc.Create(context.Background(), &domain.UserCreate{
		Email:    "existing@example.com",
		Password: "password123",
	})

	assert.Nil(t, response)
	require.Error(t, err)
	var conflictErr *domain.ConflictError
	assert.True(t, errors.As(err, &conflictErr))
}

func TestUserService_UpdateRequiresOwner(t *testing.T) {
	logger := logging.NewDiscard()
	svc := service.NewUserService(&fakeProfileUserRepository{}, logger)
	ctx := domain.ContextWithUserID(context.Background(), 42)
	email := "next@example.com"

	response, err := svc.Update(ctx, 99, &domain.UserUpdate{Email: &email})

	assert.Nil(t, response)
	require.Error(t, err)
	var forbiddenErr *domain.ForbiddenError
	assert.True(t, errors.As(err, &forbiddenErr))
}

func TestUserService_DeleteRequiresOwner(t *testing.T) {
	logger := logging.NewDiscard()
	svc := service.NewUserService(&fakeProfileUserRepository{}, logger)
	ctx := domain.ContextWithUserID(context.Background(), 42)

	err := svc.Delete(ctx, 99)

	require.Error(t, err)
	var forbiddenErr *domain.ForbiddenError
	assert.True(t, errors.As(err, &forbiddenErr))
}
