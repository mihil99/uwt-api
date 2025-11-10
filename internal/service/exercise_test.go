package service_test

import (
	"context"
	"testing"
	"time"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/mocks"
	"github.com/mihil99/uwt-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestExerciseService_Create(t *testing.T) {
	mockRepo := mocks.NewMockExerciseRepository(t)
	svc := service.NewExerciseService(mockRepo)
	t.Run("Creates exercise succesfully", func(t *testing.T) {
		mockRepo.EXPECT().
			Create(mock.Anything, mock.Anything).
			Run(func(ctx context.Context, ex *domain.Exercise) {
				ex.Id = 1
				ex.CreatedAt = time.Now()
				ex.UpdatedAt = time.Now()
			}).
			Return(nil)

		req := &domain.ExerciseCreate{
			Title:       "Test exercise",
			Description: nil,
			IsPublic:    false,
		}
		response, err := svc.Create(context.Background(), req)

		assert.IsType(t, &domain.ExerciseCreateResponse{}, response)
		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, "Test exercise", response.Title)
		assert.Equal(t, domain.Id(1), response.Id)

		mockRepo.AssertExpectations(t)
	})
}
