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

func validExerciseCreate(title string) *domain.ExerciseCreate {
	return &domain.ExerciseCreate{
		Title:        title,
		BodyPart:     domain.BodyPartChest,
		ExerciseType: domain.ExerciseTypeStrength,
		Equipment:    domain.EquipmentBarbell,
	}
}

func TestExerciseService_Create(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Creates exercise successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(ex *domain.Exercise) bool {
				return ex.Title == "Test Exercise" && ex.IsPublic == false
			})).
			Run(func(ctx context.Context, ex *domain.Exercise) {
				ex.Id = 123
				ex.CreatedAt = time.Now()
				ex.UpdatedAt = time.Now()
			}).
			Return(nil)

		req := validExerciseCreate("Test Exercise")
		response, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.Id(123), response.Id)
		assert.Equal(t, "Test Exercise", response.Title)
		assert.Equal(t, false, response.IsPublic)
		assert.Nil(t, response.Description)
	})

	t.Run("Trims whitespace from title", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(ex *domain.Exercise) bool {
				return ex.Title == "Trimmed Title"
			})).
			Run(func(ctx context.Context, ex *domain.Exercise) {
				ex.Id = 1
				ex.CreatedAt = time.Now()
				ex.UpdatedAt = time.Now()
			}).
			Return(nil)

		req := validExerciseCreate("  Trimmed Title  ")
		response, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.Equal(t, "Trimmed Title", response.Title)
	})

	t.Run("Returns ValidationError when title is empty", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		req := validExerciseCreate("")
		response, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, response)

		var validationErr *domain.ValidationError
		assert.True(t, errors.As(err, &validationErr))
		assert.Equal(t, "title", validationErr.Field)
	})

	t.Run("Returns ValidationError when title is only whitespace", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		req := validExerciseCreate("   ")
		response, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, response)

		var validationErr *domain.ValidationError
		assert.True(t, errors.As(err, &validationErr))
	})

	t.Run("Handles description field correctly", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(ex *domain.Exercise) bool {
				return ex.Description != nil && *ex.Description == "Test description"
			})).
			Run(func(ctx context.Context, ex *domain.Exercise) {
				ex.Id = 1
				ex.CreatedAt = time.Now()
				ex.UpdatedAt = time.Now()
			}).
			Return(nil)

		req := validExerciseCreate("Test")
		req.Description = helpers.StrPtr("Test description")
		response, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, response.Description)
		assert.Equal(t, "Test description", *response.Description)
	})

	t.Run("Trims whitespace from description", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(ex *domain.Exercise) bool {
				return ex.Description != nil && *ex.Description == "Trimmed description"
			})).
			Run(func(ctx context.Context, ex *domain.Exercise) {
				ex.Id = 1
				ex.CreatedAt = time.Now()
				ex.UpdatedAt = time.Now()
			}).
			Return(nil)

		req := validExerciseCreate("Test")
		req.Description = helpers.StrPtr("   Trimmed description   ")
		response, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		require.NotNil(t, response.Description)
		assert.Equal(t, "Trimmed description", *response.Description)
	})

	t.Run("Returns ValidationError when description is whitespace-only", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		req := validExerciseCreate("Test")
		req.Description = helpers.StrPtr("    ")
		response, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, response)
		var validationErr *domain.ValidationError
		assert.True(t, errors.As(err, &validationErr))
		assert.Equal(t, "description", validationErr.Field)
	})

	t.Run("Returns InternalServerError on repository database error", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.Anything).
			Return(repository.ErrDatabase)

		req := validExerciseCreate("Test")
		response, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, response)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
		assert.Equal(t, "Failed to create exercise", internalErr.Message)
	})

	t.Run("Returns InternalServerError on any repository error", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.Anything).
			Return(errors.New("unknown error"))

		req := validExerciseCreate("Test")
		response, err := svc.Create(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, response)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
	})

	t.Run("Converts ID to obfuscated domain.Id", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Create(mock.Anything, mock.Anything).
			Run(func(ctx context.Context, ex *domain.Exercise) {
				ex.Id = 999
				ex.CreatedAt = time.Now()
				ex.UpdatedAt = time.Now()
			}).
			Return(nil)

		req := validExerciseCreate("Test")
		response, err := svc.Create(ctx, req)

		assert.NoError(t, err)
		assert.Equal(t, domain.Id(999), response.Id)
	})

	t.Run("Returns ValidationError when required metadata enums are missing", func(t *testing.T) {
		tests := []struct {
			name   string
			field  string
			mutate func(req *domain.ExerciseCreate)
		}{
			{
				name:  "body part",
				field: "body_part",
				mutate: func(req *domain.ExerciseCreate) {
					req.BodyPart = domain.BodyPartUnknown
				},
			},
			{
				name:  "exercise type",
				field: "exercise_type",
				mutate: func(req *domain.ExerciseCreate) {
					req.ExerciseType = domain.ExerciseTypeUnknown
				},
			},
			{
				name:  "equipment",
				field: "equipment",
				mutate: func(req *domain.ExerciseCreate) {
					req.Equipment = domain.EquipmentUnknown
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mockRepo := mocks.NewMockExerciseRepository(t)
				svc := service.NewExerciseService(mockRepo, logger)

				req := validExerciseCreate("Test")
				tt.mutate(req)
				response, err := svc.Create(ctx, req)

				assert.Error(t, err)
				assert.Nil(t, response)

				var validationErr *domain.ValidationError
				assert.True(t, errors.As(err, &validationErr))
				assert.Equal(t, tt.field, validationErr.Field)
			})
		}
	})
}

func TestExerciseService_GetById(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Returns exercise successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		exercise := &domain.Exercise{
			Id:          123,
			Title:       "Test Exercise",
			Description: helpers.StrPtr("Description"),
			IsPublic:    true,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(123)).
			Return(exercise, nil)

		response, err := svc.GetById(ctx, 123)

		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, domain.Id(123), response.Id)
		assert.Equal(t, "Test Exercise", response.Title)
		assert.Equal(t, "Description", *response.Description)
		assert.Equal(t, true, response.IsPublic)
	})

	t.Run("Returns NotFoundError when exercise doesn't exist", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(999)).
			Return(nil, repository.ErrNotFound)

		response, err := svc.GetById(ctx, 999)

		assert.Error(t, err)
		assert.Nil(t, response)

		var notFoundErr *domain.NotFoundError
		assert.True(t, errors.As(err, &notFoundErr))
		assert.Equal(t, domain.EntityTypeExercise, notFoundErr.EntityType)
		assert.Equal(t, uint64(999), notFoundErr.Id)
	})

	t.Run("Returns InternalServerError on database error", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(123)).
			Return(nil, repository.ErrDatabase)

		response, err := svc.GetById(ctx, 123)

		assert.Error(t, err)
		assert.Nil(t, response)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
		assert.Equal(t, "Failed to retrieve exercise", internalErr.Message)
	})

	t.Run("Returns InternalServerError on unknown error", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(123)).
			Return(nil, errors.New("unknown error"))

		response, err := svc.GetById(ctx, 123)

		assert.Error(t, err)
		assert.Nil(t, response)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
	})

	t.Run("Converts entity with UserId to response DTO", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		userId := uint64(456)
		exercise := &domain.Exercise{
			Id:        123,
			UserId:    &userId,
			Title:     "User Exercise",
			IsPublic:  false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		mockRepo.EXPECT().
			GetById(mock.Anything, uint64(123)).
			Return(exercise, nil)

		response, err := svc.GetById(ctx, 123)

		assert.NoError(t, err)
		assert.NotNil(t, response.UserId)
		assert.Equal(t, domain.Id(456), *response.UserId)
	})
}

func TestExerciseService_List(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Returns list of exercises successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		exercises := []*domain.Exercise{
			&domain.Exercise{Id: 1, Title: "Exercise 1", IsPublic: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
			&domain.Exercise{Id: 2, Title: "Exercise 2", IsPublic: false, CreatedAt: time.Now(), UpdatedAt: time.Now()},
			&domain.Exercise{Id: 3, Title: "Exercise 3", IsPublic: true, CreatedAt: time.Now(), UpdatedAt: time.Now()},
		}

		mockRepo.EXPECT().
			List(mock.Anything, (*uint)(nil), (*uint)(nil)).
			Return(exercises, nil)

		responses, err := svc.List(ctx, nil, nil)

		assert.NoError(t, err)
		assert.Len(t, responses, 3)
		assert.Equal(t, "Exercise 1", responses[0].Title)
		assert.Equal(t, domain.Id(1), responses[0].Id)
		assert.Equal(t, "Exercise 2", responses[1].Title)
		assert.Equal(t, domain.Id(2), responses[1].Id)
	})

	t.Run("Returns empty list when no exercises found", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			List(mock.Anything, mock.Anything, mock.Anything).
			Return([]*domain.Exercise{}, nil)

		responses, err := svc.List(ctx, nil, nil)

		assert.NoError(t, err)
		assert.NotNil(t, responses)
		assert.Len(t, responses, 0)
	})

	t.Run("Passes limit and offset to repository", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		limit := uint(10)
		offset := uint(20)

		mockRepo.EXPECT().
			List(mock.Anything, &limit, &offset).
			Return([]*domain.Exercise{}, nil)

		_, err := svc.List(ctx, &limit, &offset)

		assert.NoError(t, err)
	})

	t.Run("Returns InternalServerError on database error", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			List(mock.Anything, mock.Anything, mock.Anything).
			Return(nil, repository.ErrDatabase)

		responses, err := svc.List(ctx, nil, nil)

		assert.Error(t, err)
		assert.Nil(t, responses)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
		assert.Equal(t, "Failed to retrieve exercises", internalErr.Message)
	})

	t.Run("Returns InternalServerError on unknown error", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			List(mock.Anything, mock.Anything, mock.Anything).
			Return(nil, errors.New("unknown error"))

		responses, err := svc.List(ctx, nil, nil)

		assert.Error(t, err)
		assert.Nil(t, responses)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
	})

	t.Run("Converts all exercise IDs to obfuscated domain.Id", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		exercises := []*domain.Exercise{
			&domain.Exercise{Id: 100, Title: "Ex1", CreatedAt: time.Now(), UpdatedAt: time.Now()},
			&domain.Exercise{Id: 200, Title: "Ex2", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		}

		mockRepo.EXPECT().
			List(mock.Anything, mock.Anything, mock.Anything).
			Return(exercises, nil)

		responses, err := svc.List(ctx, nil, nil)

		assert.NoError(t, err)
		assert.Equal(t, domain.Id(100), responses[0].Id)
		assert.Equal(t, domain.Id(200), responses[1].Id)
	})
}

func TestExerciseService_Update(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Updates exercise successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		updatedExercise := &domain.Exercise{
			Id:          1,
			Title:       "Updated Title",
			Description: helpers.StrPtr("Updated Description"),
			IsPublic:    true,
			CreatedAt:   time.Now().Add(-24 * time.Hour),
			UpdatedAt:   time.Now(),
		}

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(1), uint64(42), mock.MatchedBy(func(patch *domain.ExercisePatch) bool {
				return patch.Title != nil && *patch.Title == "Updated Title"
			})).
			Return(updatedExercise, nil)

		req := &domain.ExerciseUpdate{Title: helpers.StrPtr("Updated Title")}
		response, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, "Updated Title", response.Title)
		assert.Equal(t, domain.Id(1), response.Id)
	})

	t.Run("Propagates metadata enum fields into update patch", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		bodyPart := domain.BodyPartBack
		exerciseType := domain.ExerciseTypeCardio
		equipment := domain.EquipmentMachine

		updatedExercise := &domain.Exercise{
			Id:           1,
			Title:        "Updated Title",
			BodyPart:     bodyPart,
			ExerciseType: exerciseType,
			Equipment:    equipment,
			CreatedAt:    time.Now().Add(-24 * time.Hour),
			UpdatedAt:    time.Now(),
		}

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(1), uint64(42), mock.MatchedBy(func(patch *domain.ExercisePatch) bool {
				return patch.BodyPart != nil &&
					*patch.BodyPart == bodyPart &&
					patch.ExerciseType != nil &&
					*patch.ExerciseType == exerciseType &&
					patch.Equipment != nil &&
					*patch.Equipment == equipment
			})).
			Return(updatedExercise, nil)

		req := &domain.ExerciseUpdate{
			BodyPart:     &bodyPart,
			ExerciseType: &exerciseType,
			Equipment:    &equipment,
		}
		response, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.NotNil(t, response)
		assert.Equal(t, bodyPart, response.BodyPart)
		assert.Equal(t, exerciseType, response.ExerciseType)
		assert.Equal(t, equipment, response.Equipment)
	})

	t.Run("Trims whitespace from title before update", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		updatedExercise := &domain.Exercise{
			Id:        1,
			Title:     "Trimmed",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(1), uint64(42), mock.MatchedBy(func(patch *domain.ExercisePatch) bool {
				return patch.Title != nil && *patch.Title == "Trimmed"
			})).
			Return(updatedExercise, nil)

		req := &domain.ExerciseUpdate{Title: helpers.StrPtr("  Trimmed  ")}
		response, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.Equal(t, "Trimmed", response.Title)
	})

	t.Run("Returns ValidationError when title is empty after trimming", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		req := &domain.ExerciseUpdate{Title: helpers.StrPtr("   ")}
		response, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Nil(t, response)

		var validationErr *domain.ValidationError
		assert.True(t, errors.As(err, &validationErr))
		assert.Equal(t, "title", validationErr.Field)
		assert.Equal(t, "Title cannot be empty", validationErr.Message)
	})

	t.Run("Updates only provided fields", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		updatedExercise := &domain.Exercise{
			Id:          1,
			Title:       "Original Title",
			Description: helpers.StrPtr("New Description"),
			IsPublic:    false,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(1), uint64(42), mock.MatchedBy(func(patch *domain.ExercisePatch) bool {
				return patch.Title == nil &&
					patch.Description != nil &&
					*patch.Description == "New Description" &&
					patch.IsPublic == nil
			})).
			Return(updatedExercise, nil)

		req := &domain.ExerciseUpdate{
			Description:    helpers.StrPtr("New Description"),
			DescriptionSet: true,
		}
		response, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.Equal(t, "New Description", *response.Description)
	})

	t.Run("Can clear description when explicitly set to null", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		updatedExercise := &domain.Exercise{
			Id:          1,
			Title:       "Original Title",
			Description: nil,
			IsPublic:    false,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(1), uint64(42), mock.MatchedBy(func(patch *domain.ExercisePatch) bool {
				return patch.Description == nil && patch.ClearDescription
			})).
			Return(updatedExercise, nil)

		req := &domain.ExerciseUpdate{
			Description:    nil,
			DescriptionSet: true,
		}
		response, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		assert.Nil(t, response.Description)
	})

	t.Run("Trims description during update when provided", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		updatedExercise := &domain.Exercise{
			Id:          1,
			Title:       "Original Title",
			Description: helpers.StrPtr("Trimmed"),
			IsPublic:    false,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(1), uint64(42), mock.MatchedBy(func(patch *domain.ExercisePatch) bool {
				return patch.Description != nil && *patch.Description == "Trimmed"
			})).
			Return(updatedExercise, nil)

		req := &domain.ExerciseUpdate{
			Description:    helpers.StrPtr("  Trimmed  "),
			DescriptionSet: true,
		}
		response, err := svc.Update(ctx, 1, req)

		assert.NoError(t, err)
		require.NotNil(t, response.Description)
		assert.Equal(t, "Trimmed", *response.Description)
	})

	t.Run("Returns ValidationError when update description is whitespace-only", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		req := &domain.ExerciseUpdate{
			Description:    helpers.StrPtr("   "),
			DescriptionSet: true,
		}
		response, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Nil(t, response)
		var validationErr *domain.ValidationError
		assert.True(t, errors.As(err, &validationErr))
		assert.Equal(t, "description", validationErr.Field)
	})

	t.Run("Returns ValidationError when update enum fields are UNKNOWN", func(t *testing.T) {
		tests := []struct {
			name  string
			field string
			build func() *domain.ExerciseUpdate
		}{
			{
				name:  "body part",
				field: "body_part",
				build: func() *domain.ExerciseUpdate {
					value := domain.BodyPartUnknown
					return &domain.ExerciseUpdate{BodyPart: &value}
				},
			},
			{
				name:  "exercise type",
				field: "exercise_type",
				build: func() *domain.ExerciseUpdate {
					value := domain.ExerciseTypeUnknown
					return &domain.ExerciseUpdate{ExerciseType: &value}
				},
			},
			{
				name:  "equipment",
				field: "equipment",
				build: func() *domain.ExerciseUpdate {
					value := domain.EquipmentUnknown
					return &domain.ExerciseUpdate{Equipment: &value}
				},
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				mockRepo := mocks.NewMockExerciseRepository(t)
				svc := service.NewExerciseService(mockRepo, logger)

				response, err := svc.Update(ctx, 1, tt.build())
				assert.Error(t, err)
				assert.Nil(t, response)

				var validationErr *domain.ValidationError
				assert.True(t, errors.As(err, &validationErr))
				assert.Equal(t, tt.field, validationErr.Field)
			})
		}
	})

	t.Run("Returns NotFoundError when exercise doesn't exist", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(999), uint64(42), mock.Anything).
			Return(nil, repository.ErrNotFound)

		req := &domain.ExerciseUpdate{Title: helpers.StrPtr("Test")}
		response, err := svc.Update(ctx, 999, req)

		assert.Error(t, err)
		assert.Nil(t, response)

		var notFoundErr *domain.NotFoundError
		assert.True(t, errors.As(err, &notFoundErr))
		assert.Equal(t, domain.EntityTypeExercise, notFoundErr.EntityType)
		assert.Equal(t, uint64(999), notFoundErr.Id)
	})

	t.Run("Returns InternalServerError on database error", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(1), uint64(42), mock.Anything).
			Return(nil, repository.ErrDatabase)

		req := &domain.ExerciseUpdate{Title: helpers.StrPtr("Test")}
		response, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Nil(t, response)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
		assert.Equal(t, "Failed to update exercise", internalErr.Message)
	})

	t.Run("Returns InternalServerError on unknown error", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Update(mock.Anything, uint64(1), uint64(42), mock.Anything).
			Return(nil, errors.New("unknown error"))

		req := &domain.ExerciseUpdate{Title: helpers.StrPtr("Test")}
		response, err := svc.Update(ctx, 1, req)

		assert.Error(t, err)
		assert.Nil(t, response)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
	})
}

func TestExerciseService_Delete(t *testing.T) {
	ctx := domain.ContextWithUserID(context.Background(), 42)
	logger := logging.NewDiscard()

	t.Run("Deletes exercise successfully", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Delete(mock.Anything, uint64(1), uint64(42)).
			Return(nil)

		err := svc.Delete(ctx, 1)

		assert.NoError(t, err)
	})

	t.Run("Returns NotFoundError when exercise doesn't exist", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Delete(mock.Anything, uint64(999), uint64(42)).
			Return(repository.ErrNotFound)

		err := svc.Delete(ctx, 999)

		assert.Error(t, err)

		var notFoundErr *domain.NotFoundError
		assert.True(t, errors.As(err, &notFoundErr))
		assert.Equal(t, domain.EntityTypeExercise, notFoundErr.EntityType)
		assert.Equal(t, uint64(999), notFoundErr.Id)
	})

	t.Run("Returns InternalServerError on database error", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Delete(mock.Anything, uint64(1), uint64(42)).
			Return(repository.ErrDatabase)

		err := svc.Delete(ctx, 1)

		assert.Error(t, err)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
		assert.Equal(t, "Failed to delete exercise", internalErr.Message)
	})

	t.Run("Returns InternalServerError on unknown error", func(t *testing.T) {
		mockRepo := mocks.NewMockExerciseRepository(t)
		svc := service.NewExerciseService(mockRepo, logger)

		mockRepo.EXPECT().
			Delete(mock.Anything, uint64(1), uint64(42)).
			Return(errors.New("unknown error"))

		err := svc.Delete(ctx, 1)

		assert.Error(t, err)

		var internalErr *domain.InternalServerError
		assert.True(t, errors.As(err, &internalErr))
	})
}
