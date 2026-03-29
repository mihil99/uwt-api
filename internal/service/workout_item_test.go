package service_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/mocks"
	"github.com/mihil99/uwt-api/internal/platform/logging"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/mihil99/uwt-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestWorkoutItemService_Create(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Creates workout item successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutItemRepository(t)
		svc := service.NewWorkoutItemService(mockRepo, logger)

		mockRepo.EXPECT().
			Create(mock.Anything, uint64(42), mock.MatchedBy(func(item *domain.WorkoutItem) bool {
				return item.WorkoutId == 10 &&
					item.Exercise1Id == 100 &&
					item.OrderIndex == 1 &&
					item.SetsId == 200
			})).
			Run(func(ctx context.Context, ownerId uint64, item *domain.WorkoutItem) {
				item.Id = 300
				item.CreatedAt = time.Now()
				item.UpdatedAt = time.Now()
			}).
			Return(nil)

		response, err := svc.Create(ctx, 10, &domain.WorkoutItemCreate{
			Exercise1Id: domain.Id(100),
			OrderIndex:  1,
			SetsId:      domain.Id(200),
		})
		require.NoError(t, err)
		require.NotNil(t, response)
		assert.Equal(t, domain.Id(300), response.Id)
	})

	t.Run("Returns validation error when payload invalid", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutItemRepository(t)
		svc := service.NewWorkoutItemService(mockRepo, logger)

		response, err := svc.Create(ctx, 10, &domain.WorkoutItemCreate{
			Exercise1Id: domain.Id(0),
			OrderIndex:  0,
			SetsId:      domain.Id(0),
		})
		assert.Error(t, err)
		assert.Nil(t, response)

		var validationErr *domain.ValidationError
		assert.True(t, errors.As(err, &validationErr))
	})

	t.Run("Returns unauthorized when context missing", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutItemRepository(t)
		svc := service.NewWorkoutItemService(mockRepo, logger)

		response, err := svc.Create(context.Background(), 10, &domain.WorkoutItemCreate{
			Exercise1Id: domain.Id(100),
			OrderIndex:  1,
			SetsId:      domain.Id(200),
		})
		assert.Error(t, err)
		assert.Nil(t, response)

		var unauthorizedErr *domain.UnauthorizedError
		assert.True(t, errors.As(err, &unauthorizedErr))
	})
}

func TestWorkoutItemService_GetById(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Returns workout item successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutItemRepository(t)
		svc := service.NewWorkoutItemService(mockRepo, logger)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(42), uint64(11)).
			Return(&domain.WorkoutItem{
				Id:          11,
				WorkoutId:   10,
				Exercise1Id: 100,
				OrderIndex:  1,
				SetsId:      200,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}, nil)

		response, err := svc.GetById(ctx, 11)
		require.NoError(t, err)
		assert.Equal(t, domain.Id(11), response.Id)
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
				mockRepo := mocks.NewMockWorkoutItemRepository(t)
				svc := service.NewWorkoutItemService(mockRepo, logger)
				mockRepo.EXPECT().
					GetById(mock.Anything, uint64(42), uint64(11)).
					Return(nil, tt.repoErr)

				response, err := svc.GetById(ctx, 11)
				assert.Error(t, err)
				assert.Nil(t, response)
				tt.assert(t, err)
			})
		}
	})
}

func TestWorkoutItemService_ListByWorkoutId(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Returns list successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutItemRepository(t)
		svc := service.NewWorkoutItemService(mockRepo, logger)

		limit := uint(5)
		offset := uint(2)
		mockRepo.EXPECT().
			ListByWorkoutId(mock.Anything, uint64(42), uint64(10), &limit, &offset).
			Return([]*domain.WorkoutItem{
				{Id: 1, WorkoutId: 10, Exercise1Id: 100, OrderIndex: 1, SetsId: 200},
				{Id: 2, WorkoutId: 10, Exercise1Id: 101, OrderIndex: 2, SetsId: 200},
			}, nil)

		response, err := svc.ListByWorkoutId(ctx, 10, &limit, &offset)
		require.NoError(t, err)
		assert.Len(t, response, 2)
	})

	t.Run("Maps not found to workout entity", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutItemRepository(t)
		svc := service.NewWorkoutItemService(mockRepo, logger)

		mockRepo.EXPECT().
			ListByWorkoutId(mock.Anything, uint64(42), uint64(999), (*uint)(nil), (*uint)(nil)).
			Return(nil, repository.ErrNotFound)

		response, err := svc.ListByWorkoutId(ctx, 999, nil, nil)
		assert.Error(t, err)
		assert.Nil(t, response)
		var notFoundErr *domain.NotFoundError
		assert.True(t, errors.As(err, &notFoundErr))
		assert.Equal(t, domain.EntityTypeWorkout, notFoundErr.EntityType)
	})
}

func TestWorkoutItemService_Update(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Updates workout item successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutItemRepository(t)
		svc := service.NewWorkoutItemService(mockRepo, logger)

		exercise2 := domain.Id(101)
		sets := domain.Id(201)
		mockRepo.EXPECT().
			Update(mock.Anything, uint64(42), uint64(11), mock.MatchedBy(func(patch *domain.WorkoutItemPatch) bool {
				return patch.Exercise2Id != nil &&
					*patch.Exercise2Id == uint64(exercise2) &&
					patch.SetsId != nil &&
					*patch.SetsId == uint64(sets)
			})).
			Return(&domain.WorkoutItem{
				Id:          11,
				WorkoutId:   10,
				Exercise1Id: 100,
				Exercise2Id: helpers.Uint64Ptr(101),
				OrderIndex:  1,
				SetsId:      201,
				CreatedAt:   time.Now().Add(-time.Hour),
				UpdatedAt:   time.Now(),
			}, nil)

		response, err := svc.Update(ctx, 11, &domain.WorkoutItemUpdate{
			Exercise2Id: &exercise2,
			SetsId:      &sets,
		})
		require.NoError(t, err)
		require.NotNil(t, response.Exercise2Id)
		assert.Equal(t, domain.Id(101), *response.Exercise2Id)
	})

	t.Run("Returns validation error for invalid order index", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutItemRepository(t)
		svc := service.NewWorkoutItemService(mockRepo, logger)

		zero := uint8(0)
		response, err := svc.Update(ctx, 11, &domain.WorkoutItemUpdate{OrderIndex: &zero})
		assert.Error(t, err)
		assert.Nil(t, response)
		var validationErr *domain.ValidationError
		assert.True(t, errors.As(err, &validationErr))
	})
}

func TestWorkoutItemService_Delete(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Deletes workout item successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockWorkoutItemRepository(t)
		svc := service.NewWorkoutItemService(mockRepo, logger)

		mockRepo.EXPECT().
			Delete(mock.Anything, uint64(42), uint64(11)).
			Return(nil)

		err := svc.Delete(ctx, 11)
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
				mockRepo := mocks.NewMockWorkoutItemRepository(t)
				svc := service.NewWorkoutItemService(mockRepo, logger)
				mockRepo.EXPECT().
					Delete(mock.Anything, uint64(42), uint64(11)).
					Return(tt.repoErr)

				err := svc.Delete(ctx, 11)
				assert.Error(t, err)
				tt.assert(t, err)
			})
		}
	})
}
