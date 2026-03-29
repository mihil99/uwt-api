package service_test

import (
	"context"
	"encoding/json"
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

func straightSetPayload() json.RawMessage {
	return json.RawMessage(`{"sets":[{"reps":8,"weight":100}]}`)
}

func TestSetService_Create(t *testing.T) {
	ctx := context.Background()
	logger := logging.NewDiscard()

	t.Run("Creates set using existing set information", func(t *testing.T) {
		mockRepo := mocks.NewMockSetRepository(t)
		svc := service.NewSetService(mockRepo, logger)

		normalized, err := domain.NormalizeSetInformation(domain.SetTypeStraight, straightSetPayload())
		require.NoError(t, err)
		hash, err := domain.HashSetConfiguration(domain.SetTypeStraight, normalized)
		require.NoError(t, err)

		mockRepo.EXPECT().
			GetSetInformationByHash(mock.Anything, hash).
			Return(&domain.SetInformationRecord{
				Id:             44,
				Type:           domain.SetTypeStraight,
				SetInformation: normalized,
				Hash:           hash,
				CreatedAt:      time.Now(),
			}, nil)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(set *domain.Set) bool {
				return set.SetInformationId == 44
			})).
			Run(func(ctx context.Context, set *domain.Set) {
				set.Id = 10
				set.CreatedAt = time.Now()
				set.UpdatedAt = time.Now()
			}).
			Return(nil)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(10)).
			Return(&domain.Set{
				Id:               10,
				SetInformationId: 44,
				Type:             domain.SetTypeStraight,
				SetInformation:   normalized,
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
			}, nil)

		response, err := svc.Create(ctx, &domain.SetCreate{
			Type:           domain.SetTypeStraight,
			SetInformation: straightSetPayload(),
		})
		require.NoError(t, err)
		require.NotNil(t, response)
		assert.Equal(t, domain.Id(10), response.Id)
	})

	t.Run("Creates set information when hash not found", func(t *testing.T) {
		mockRepo := mocks.NewMockSetRepository(t)
		svc := service.NewSetService(mockRepo, logger)

		normalized, err := domain.NormalizeSetInformation(domain.SetTypeStraight, straightSetPayload())
		require.NoError(t, err)
		hash, err := domain.HashSetConfiguration(domain.SetTypeStraight, normalized)
		require.NoError(t, err)

		mockRepo.EXPECT().
			GetSetInformationByHash(mock.Anything, hash).
			Return(nil, repository.ErrNotFound)

		mockRepo.EXPECT().
			CreateSetInformation(mock.Anything, mock.MatchedBy(func(info *domain.SetInformationRecord) bool {
				return info.Type == domain.SetTypeStraight &&
					string(info.SetInformation) == string(normalized) &&
					info.Hash == hash
			})).
			Run(func(ctx context.Context, info *domain.SetInformationRecord) {
				info.Id = 99
				info.CreatedAt = time.Now()
			}).
			Return(nil)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(set *domain.Set) bool {
				return set.SetInformationId == 99
			})).
			Run(func(ctx context.Context, set *domain.Set) {
				set.Id = 11
				set.CreatedAt = time.Now()
				set.UpdatedAt = time.Now()
			}).
			Return(nil)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(11)).
			Return(&domain.Set{
				Id:               11,
				SetInformationId: 99,
				Type:             domain.SetTypeStraight,
				SetInformation:   normalized,
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
			}, nil)

		response, err := svc.Create(ctx, &domain.SetCreate{
			Type:           domain.SetTypeStraight,
			SetInformation: straightSetPayload(),
		})
		require.NoError(t, err)
		assert.Equal(t, domain.Id(11), response.Id)
	})

	t.Run("Resolves set information dedupe race", func(t *testing.T) {
		mockRepo := mocks.NewMockSetRepository(t)
		svc := service.NewSetService(mockRepo, logger)

		normalized, err := domain.NormalizeSetInformation(domain.SetTypeStraight, straightSetPayload())
		require.NoError(t, err)
		hash, err := domain.HashSetConfiguration(domain.SetTypeStraight, normalized)
		require.NoError(t, err)

		mockRepo.EXPECT().
			GetSetInformationByHash(mock.Anything, hash).
			Return(nil, repository.ErrNotFound).
			Once()
		mockRepo.EXPECT().
			CreateSetInformation(mock.Anything, mock.Anything).
			Return(repository.ErrConflict)
		mockRepo.EXPECT().
			GetSetInformationByHash(mock.Anything, hash).
			Return(&domain.SetInformationRecord{
				Id:             77,
				Type:           domain.SetTypeStraight,
				SetInformation: normalized,
				Hash:           hash,
				CreatedAt:      time.Now(),
			}, nil).
			Once()

		mockRepo.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(set *domain.Set) bool {
				return set.SetInformationId == 77
			})).
			Run(func(ctx context.Context, set *domain.Set) {
				set.Id = 12
				set.CreatedAt = time.Now()
				set.UpdatedAt = time.Now()
			}).
			Return(nil)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(12)).
			Return(&domain.Set{
				Id:               12,
				SetInformationId: 77,
				Type:             domain.SetTypeStraight,
				SetInformation:   normalized,
				CreatedAt:        time.Now(),
				UpdatedAt:        time.Now(),
			}, nil)

		response, err := svc.Create(ctx, &domain.SetCreate{
			Type:           domain.SetTypeStraight,
			SetInformation: straightSetPayload(),
		})
		require.NoError(t, err)
		assert.Equal(t, domain.Id(12), response.Id)
	})

	t.Run("Returns validation error for invalid set information", func(t *testing.T) {
		mockRepo := mocks.NewMockSetRepository(t)
		svc := service.NewSetService(mockRepo, logger)

		response, err := svc.Create(ctx, &domain.SetCreate{
			Type:           domain.SetTypeDrop,
			SetInformation: json.RawMessage(`{"initial":{"reps":0},"drops":[]}`),
		})
		assert.Error(t, err)
		assert.Nil(t, response)

		var validationErr *domain.ValidationError
		assert.True(t, errors.As(err, &validationErr))
		assert.Equal(t, "setInformation", validationErr.Field)
	})
}

func TestSetService_GetById(t *testing.T) {
	ctx := context.Background()
	logger := logging.NewDiscard()

	t.Run("Returns set successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockSetRepository(t)
		svc := service.NewSetService(mockRepo, logger)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(10)).
			Return(&domain.Set{
				Id:             10,
				Type:           domain.SetTypeStraight,
				SetInformation: straightSetPayload(),
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}, nil)

		response, err := svc.GetById(ctx, 10)
		require.NoError(t, err)
		assert.Equal(t, domain.Id(10), response.Id)
	})

	t.Run("Maps not found error", func(t *testing.T) {
		mockRepo := mocks.NewMockSetRepository(t)
		svc := service.NewSetService(mockRepo, logger)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(404)).
			Return(nil, repository.ErrNotFound)

		response, err := svc.GetById(ctx, 404)
		assert.Error(t, err)
		assert.Nil(t, response)
		var notFoundErr *domain.NotFoundError
		assert.True(t, errors.As(err, &notFoundErr))
		assert.Equal(t, domain.EntityTypeSet, notFoundErr.EntityType)
	})
}

func TestSetService_List(t *testing.T) {
	ctx := context.Background()
	logger := logging.NewDiscard()

	t.Run("Returns list successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockSetRepository(t)
		svc := service.NewSetService(mockRepo, logger)

		limit := uint(5)
		offset := uint(2)
		mockRepo.EXPECT().
			List(mock.Anything, &limit, &offset).
			Return([]*domain.Set{
				{Id: 1, Type: domain.SetTypeStraight, SetInformation: straightSetPayload()},
				{Id: 2, Type: domain.SetTypeDrop, SetInformation: json.RawMessage(`{"initial":{"reps":8},"drops":[{"reps":6}]}`)},
			}, nil)

		response, err := svc.List(ctx, &limit, &offset)
		require.NoError(t, err)
		assert.Len(t, response, 2)
		assert.Equal(t, domain.Id(1), response[0].Id)
	})
}

func TestSetService_Update(t *testing.T) {
	ctx := context.Background()
	logger := logging.NewDiscard()

	t.Run("Updates set by repointing set information id", func(t *testing.T) {
		mockRepo := mocks.NewMockSetRepository(t)
		svc := service.NewSetService(mockRepo, logger)

		payload := json.RawMessage(`{"initial":{"reps":8},"drops":[{"reps":6}]}`)
		normalized, err := domain.NormalizeSetInformation(domain.SetTypeDrop, payload)
		require.NoError(t, err)
		hash, err := domain.HashSetConfiguration(domain.SetTypeDrop, normalized)
		require.NoError(t, err)

		mockRepo.EXPECT().
			GetSetInformationByHash(mock.Anything, hash).
			Return(&domain.SetInformationRecord{
				Id:             200,
				Type:           domain.SetTypeDrop,
				SetInformation: normalized,
				Hash:           hash,
				CreatedAt:      time.Now(),
			}, nil)

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(50), uint64(200)).
			Return(&domain.Set{
				Id:               50,
				SetInformationId: 200,
				Type:             domain.SetTypeDrop,
				SetInformation:   normalized,
				CreatedAt:        time.Now().Add(-time.Hour),
				UpdatedAt:        time.Now(),
			}, nil)

		response, err := svc.Update(ctx, 50, &domain.SetUpdate{
			Type:           domain.SetTypeDrop,
			SetInformation: payload,
		})
		require.NoError(t, err)
		assert.Equal(t, domain.Id(50), response.Id)
		assert.Equal(t, domain.SetTypeDrop, response.Type)
	})

	t.Run("Maps not found on update", func(t *testing.T) {
		mockRepo := mocks.NewMockSetRepository(t)
		svc := service.NewSetService(mockRepo, logger)

		normalized, err := domain.NormalizeSetInformation(domain.SetTypeStraight, straightSetPayload())
		require.NoError(t, err)
		hash, err := domain.HashSetConfiguration(domain.SetTypeStraight, normalized)
		require.NoError(t, err)

		mockRepo.EXPECT().
			GetSetInformationByHash(mock.Anything, hash).
			Return(&domain.SetInformationRecord{
				Id:             44,
				Type:           domain.SetTypeStraight,
				SetInformation: normalized,
				Hash:           hash,
				CreatedAt:      time.Now(),
			}, nil)

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(999), uint64(44)).
			Return(nil, repository.ErrNotFound)

		response, err := svc.Update(ctx, 999, &domain.SetUpdate{
			Type:           domain.SetTypeStraight,
			SetInformation: straightSetPayload(),
		})
		assert.Error(t, err)
		assert.Nil(t, response)
		var notFoundErr *domain.NotFoundError
		assert.True(t, errors.As(err, &notFoundErr))
	})
}

func TestSetService_Delete(t *testing.T) {
	ctx := context.Background()
	logger := logging.NewDiscard()

	t.Run("Deletes set successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockSetRepository(t)
		svc := service.NewSetService(mockRepo, logger)

		mockRepo.EXPECT().
			Delete(mock.Anything, uint64(9)).
			Return(nil)

		err := svc.Delete(ctx, 9)
		assert.NoError(t, err)
	})

	t.Run("Maps not found and internal errors", func(t *testing.T) {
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
				name:    "internal",
				repoErr: repository.ErrDatabase,
				assert: func(t *testing.T, err error) {
					var target *domain.InternalServerError
					assert.True(t, errors.As(err, &target))
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mockRepo := mocks.NewMockSetRepository(t)
				svc := service.NewSetService(mockRepo, logger)

				mockRepo.EXPECT().
					Delete(mock.Anything, uint64(9)).
					Return(tt.repoErr)

				err := svc.Delete(ctx, 9)
				assert.Error(t, err)
				tt.assert(t, err)
			})
		}
	})
}
