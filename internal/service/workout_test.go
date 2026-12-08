package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/mocks"
	"github.com/mihil99/uwt-api/internal/platform/logging"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/mihil99/uwt-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestWorkoutService_Create(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Creates workout successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(workout *domain.Workout) bool {
				return workout.UserId == 42 && workout.Title == "Push Day"
			})).
			Run(func(ctx context.Context, workout *domain.Workout) {
				workout.Id = 123
				workout.CreatedAt = time.Now()
				workout.UpdatedAt = time.Now()
			}).
			Return(nil)

		response, err := svc.Create(ctx, &domain.WorkoutCreate{Title: "  Push Day  "})
		assert.NoError(t, err)
		require.NotNil(t, response)
		assert.Equal(t, domain.Id(123), response.Id)
		assert.Equal(t, domain.Id(42), response.UserId)
		assert.Equal(t, "Push Day", response.Title)
	})

	t.Run("Returns ValidationError when title is empty", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		response, err := svc.Create(ctx, &domain.WorkoutCreate{Title: "   "})
		assert.Error(t, err)
		assert.Nil(t, response)

		var validationErr *domain.ValidationError
		assert.True(t, errors.As(err, &validationErr))
		assert.Equal(t, "title", validationErr.Field)
	})

	t.Run("Returns UnauthorizedError when user context missing", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		response, err := svc.Create(context.Background(), &domain.WorkoutCreate{Title: "Push Day"})
		assert.Error(t, err)
		assert.Nil(t, response)

		var unauthorizedErr *domain.UnauthorizedError
		assert.True(t, errors.As(err, &unauthorizedErr))
	})

	t.Run("Returns InternalServerError on repository error", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.Anything).
			Return(repository.ErrDatabase)

		response, err := svc.Create(ctx, &domain.WorkoutCreate{Title: "Push Day"})
		assert.Error(t, err)
		assert.Nil(t, response)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
		assert.Equal(t, "Failed to create workout", internalErr.Message)
	})
}

func TestWorkoutService_GetById(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Returns workout successfully for owner", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(11)).
			Return(&domain.Workout{
				Id:        11,
				UserId:    42,
				Title:     "Pull Day",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil)

		response, err := svc.GetById(ctx, 11)
		assert.NoError(t, err)
		require.NotNil(t, response)
		assert.Equal(t, domain.Id(11), response.Id)
		assert.Equal(t, domain.Id(42), response.UserId)
	})

	t.Run("Returns ForbiddenError when workout owned by another user", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(11)).
			Return(&domain.Workout{
				Id:        11,
				UserId:    7,
				Title:     "Other",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil)

		response, err := svc.GetById(ctx, 11)
		assert.Error(t, err)
		assert.Nil(t, response)

		var forbiddenErr *domain.ForbiddenError
		assert.True(t, errors.As(err, &forbiddenErr))
	})

	t.Run("Returns NotFoundError when workout not found", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(999)).
			Return(nil, repository.ErrNotFound)

		response, err := svc.GetById(ctx, 999)
		assert.Error(t, err)
		assert.Nil(t, response)

		var notFoundErr *domain.NotFoundError
		assert.True(t, errors.As(err, &notFoundErr))
		assert.Equal(t, domain.EntityTypeWorkout, notFoundErr.EntityType)
		assert.Equal(t, uint64(999), notFoundErr.Id)
	})

	t.Run("Returns UnauthorizedError when user context missing", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		response, err := svc.GetById(context.Background(), 1)
		assert.Error(t, err)
		assert.Nil(t, response)

		var unauthorizedErr *domain.UnauthorizedError
		assert.True(t, errors.As(err, &unauthorizedErr))
	})
}

func TestWorkoutService_List(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Returns only actor-owned workouts", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		now := time.Now()
		mockRepo.On("ListByOwner", mock.Anything, uint64(42), (*bool)(nil), (*uint)(nil), (*uint)(nil)).
			Return([]*domain.Workout{
				{Id: 1, UserId: 42, Title: "Mine A", CreatedAt: now, UpdatedAt: now},
				{Id: 3, UserId: 42, Title: "Mine B", CreatedAt: now, UpdatedAt: now},
			}, nil).
			Once()

		response, err := svc.List(ctx, nil, nil)
		assert.NoError(t, err)
		assert.Len(t, response, 2)
		assert.Equal(t, "Mine A", response[0].Title)
		assert.Equal(t, "Mine B", response[1].Title)
	})

	t.Run("Passes limit and offset to repository", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		limit := uint(10)
		offset := uint(5)
		mockRepo.On("ListByOwner", mock.Anything, uint64(42), (*bool)(nil), &limit, &offset).
			Return([]*domain.Workout{}, nil).
			Once()

		response, err := svc.List(ctx, &limit, &offset)
		assert.NoError(t, err)
		assert.Len(t, response, 0)
	})

	t.Run("Returns UnauthorizedError when user context missing", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		response, err := svc.List(context.Background(), nil, nil)
		assert.Error(t, err)
		assert.Nil(t, response)

		var unauthorizedErr *domain.UnauthorizedError
		assert.True(t, errors.As(err, &unauthorizedErr))
	})
}

func TestWorkoutService_Update(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Updates workout successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(7), uint64(42), mock.MatchedBy(func(patch *domain.WorkoutPatch) bool {
				return patch.Title != nil && *patch.Title == "Updated"
			})).
			Return(&domain.Workout{
				Id:        7,
				UserId:    42,
				Title:     "Updated",
				CreatedAt: time.Now().Add(-time.Hour),
				UpdatedAt: time.Now(),
			}, nil)

		response, err := svc.Update(ctx, 7, &domain.WorkoutUpdate{Title: strPtr("  Updated  ")})
		assert.NoError(t, err)
		require.NotNil(t, response)
		assert.Equal(t, "Updated", response.Title)
	})

	t.Run("Returns ValidationError when title is empty after trimming", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		response, err := svc.Update(ctx, 7, &domain.WorkoutUpdate{Title: strPtr("   ")})
		assert.Error(t, err)
		assert.Nil(t, response)

		var validationErr *domain.ValidationError
		assert.True(t, errors.As(err, &validationErr))
		assert.Equal(t, "title", validationErr.Field)
	})

	t.Run("Maps repository ownership errors", func(t *testing.T) {
		tests := []struct {
			name    string
			repoErr error
			assert  func(t *testing.T, err error)
		}{
			{
				name:    "not_found",
				repoErr: repository.ErrNotFound,
				assert: func(t *testing.T, err error) {
					var target *domain.NotFoundError
					assert.True(t, errors.As(err, &target))
				},
			},
			{
				name:    "forbidden",
				repoErr: repository.ErrForbidden,
				assert: func(t *testing.T, err error) {
					var target *domain.ForbiddenError
					assert.True(t, errors.As(err, &target))
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mockRepo := mocks.NewMockWorkoutRepository(t)
				svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)
				mockRepo.EXPECT().
					Update(mock.Anything, uint64(7), uint64(42), mock.Anything).
					Return(nil, tt.repoErr)

				response, err := svc.Update(ctx, 7, &domain.WorkoutUpdate{})
				assert.Error(t, err)
				assert.Nil(t, response)
				tt.assert(t, err)
			})
		}
	})
}

func TestWorkoutService_Delete(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Deletes workout successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		mockRepo.EXPECT().
			Delete(mock.Anything, uint64(5), uint64(42)).
			Return(nil)

		err := svc.Delete(ctx, 5)
		assert.NoError(t, err)
	})

	t.Run("Maps not found and forbidden errors", func(t *testing.T) {
		tests := []struct {
			name    string
			repoErr error
			assert  func(t *testing.T, err error)
		}{
			{
				name:    "not_found",
				repoErr: repository.ErrNotFound,
				assert: func(t *testing.T, err error) {
					var target *domain.NotFoundError
					assert.True(t, errors.As(err, &target))
				},
			},
			{
				name:    "forbidden",
				repoErr: repository.ErrForbidden,
				assert: func(t *testing.T, err error) {
					var target *domain.ForbiddenError
					assert.True(t, errors.As(err, &target))
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mockRepo := mocks.NewMockWorkoutRepository(t)
				svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

				mockRepo.EXPECT().
					Delete(mock.Anything, uint64(5), uint64(42)).
					Return(tt.repoErr)

				err := svc.Delete(ctx, 5)
				assert.Error(t, err)
				tt.assert(t, err)
			})
		}
	})

	t.Run("Returns UnauthorizedError when user context missing", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutRepository(t)
		svc := service.NewWorkoutService(nil, mockRepo, nil, nil, logger)

		err := svc.Delete(context.Background(), 5)
		assert.Error(t, err)

		var unauthorizedErr *domain.UnauthorizedError
		assert.True(t, errors.As(err, &unauthorizedErr))
	})
}

func strPtr(s string) *string {
	return &s
}
