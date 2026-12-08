// Package service provides business logic layer implementations.
package service

import (
	"context"
	"errors"
	"strings"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/rs/zerolog"
)

// exerciseService is the implementation of domain.ExerciseService.
// Handles exercise business logic including validation and data transformation.
type exerciseService struct {
	repo   domain.ExerciseRepository
	logger *zerolog.Logger
}

// NewExerciseService creates a new exercise service with the given repository.
func NewExerciseService(repo domain.ExerciseRepository, logger *zerolog.Logger) domain.ExerciseService {
	childLogger := logger.With().Str("service", "exercise").Logger()
	return &exerciseService{
		repo:   repo,
		logger: &childLogger,
	}
}

// Create creates a new exercise.
// Validates and trims the title before creation.
// Returns error if title is empty or creation fails.
func (s *exerciseService) Create(ctx context.Context, exerciseCreate *domain.ExerciseCreate) (*domain.ExerciseResponse, error) {
	title := strings.TrimSpace(exerciseCreate.Title)
	if title == "" {
		s.logger.Info().Msg("exerciseCreate.Title is empty")
		return nil, &domain.ValidationError{Field: "title", Message: "Title is required"}
	}
	if err := validateRequiredEnum("body_part", "Body part", exerciseCreate.BodyPart, domain.BodyPartUnknown); err != nil {
		return nil, err
	}
	if err := validateRequiredEnum("exercise_type", "Exercise type", exerciseCreate.ExerciseType, domain.ExerciseTypeUnknown); err != nil {
		return nil, err
	}
	if err := validateRequiredEnum("equipment", "Equipment", exerciseCreate.Equipment, domain.EquipmentUnknown); err != nil {
		return nil, err
	}
	description, err := normalizeOptionalDescription(exerciseCreate.Description)
	if err != nil {
		return nil, err
	}

	exercise := domain.Exercise{
		Title:        title,
		Description:  description,
		BodyPart:     exerciseCreate.BodyPart,
		ExerciseType: exerciseCreate.ExerciseType,
		Equipment:    exerciseCreate.Equipment,
		IsPublic:     exerciseCreate.IsPublic,
	}
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}
	exercise.UserId = &actorUserId
	if err := s.repo.Create(ctx, &exercise); err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "create").
			Str("title", exercise.Title).
			Bool("is_public", exercise.IsPublic).
			Msg("failed to create exercise")
		return nil, &domain.InternalServerError{Message: "Failed to create exercise"}
	}
	response := toExerciseResponse(&exercise)
	return response, nil
}

// GetById retrieves an exercise by ID.
// Returns error if exercise not found.
func (s *exerciseService) GetById(ctx context.Context, id uint64) (*domain.ExerciseResponse, error) {
	exercise, err := s.repo.GetById(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.logger.Info().
				Uint64("id", id).
				Msg("exercise not found")
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeExercise, Id: id}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "get_by_id").
			Uint64("id", id).
			Msg("failed to retrieve exercise")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve exercise"}
	}
	response := toExerciseResponse(exercise)
	return response, nil
}

// List retrieves a paginated list of exercises.
// Limit defaults to 50, offset defaults to 0 if not provided.
// Returns empty slice if no exercises found.
func (s *exerciseService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.ExerciseResponse, error) {
	exercises, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "list").
			Msg("failed to retrieve exercises")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve exercises"}
	}
	responses := make([]domain.ExerciseResponse, 0, len(exercises))
	for _, exercise := range exercises {
		responses = append(responses, *toExerciseResponse(exercise))
	}
	return responses, nil
}

// Search retrieves exercises with optional metadata and title filters.
func (s *exerciseService) Search(ctx context.Context, filters *domain.ExerciseListFilters, limit *uint, offset *uint) ([]domain.ExerciseResponse, error) {
	exercises, err := s.repo.Search(ctx, filters, limit, offset)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "search").
			Msg("failed to search exercises")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve exercises"}
	}

	responses := make([]domain.ExerciseResponse, 0, len(exercises))
	for _, exercise := range exercises {
		responses = append(responses, *toExerciseResponse(exercise))
	}
	return responses, nil
}

// Update modifies an existing exercise.
// Validates and trims the title if provided.
// Returns error if title is empty or update fails.
func (s *exerciseService) Update(ctx context.Context, id uint64, exerciseUpdate *domain.ExerciseUpdate) (*domain.ExerciseResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	if exerciseUpdate.Title != nil {
		*exerciseUpdate.Title = strings.TrimSpace(*exerciseUpdate.Title)
		if *exerciseUpdate.Title == "" {
			s.logger.Info().Msg("exerciseUpdate.Title is empty")
			return nil, &domain.ValidationError{Field: "title", Message: "Title cannot be empty"}
		}
	}
	if err := validateOptionalEnum("body_part", "Body part", exerciseUpdate.BodyPart, domain.BodyPartUnknown); err != nil {
		return nil, err
	}
	if err := validateOptionalEnum("exercise_type", "Exercise type", exerciseUpdate.ExerciseType, domain.ExerciseTypeUnknown); err != nil {
		return nil, err
	}
	if err := validateOptionalEnum("equipment", "Equipment", exerciseUpdate.Equipment, domain.EquipmentUnknown); err != nil {
		return nil, err
	}

	patch := &domain.ExercisePatch{
		Title:        exerciseUpdate.Title,
		BodyPart:     exerciseUpdate.BodyPart,
		ExerciseType: exerciseUpdate.ExerciseType,
		Equipment:    exerciseUpdate.Equipment,
		IsPublic:     exerciseUpdate.IsPublic,
	}
	if exerciseUpdate.DescriptionSet {
		description, err := normalizeOptionalDescription(exerciseUpdate.Description)
		if err != nil {
			return nil, err
		}
		patch.Description = description
		if exerciseUpdate.Description == nil {
			patch.ClearDescription = true
		}
	}

	exercise, err := s.repo.Update(ctx, id, actorUserId, patch)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.logger.Info().
				Uint64("id", id).
				Msg("exercise not found for update")
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeExercise, Id: id}
		}
		if errors.Is(err, repository.ErrForbidden) {
			s.logger.Warn().
				Uint64("id", id).
				Uint64("actor_user_id", actorUserId).
				Msg("forbidden exercise update attempt")
			return nil, &domain.ForbiddenError{Message: "You do not own this exercise"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "update").
			Uint64("id", id).
			Msg("failed to update exercise")
		return nil, &domain.InternalServerError{Message: "Failed to update exercise"}
	}
	response := toExerciseResponse(exercise)
	return response, nil
}

// Delete performs a soft delete on an exercise.
// Returns error if exercise not found or deletion fails.
func (s *exerciseService) Delete(ctx context.Context, id uint64) error {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	err := s.repo.Delete(ctx, id, actorUserId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.logger.Info().
				Uint64("id", id).
				Msg("exercise not found for deletion")
			return &domain.NotFoundError{EntityType: domain.EntityTypeExercise, Id: id}
		}
		if errors.Is(err, repository.ErrForbidden) {
			s.logger.Warn().
				Uint64("id", id).
				Uint64("actor_user_id", actorUserId).
				Msg("forbidden exercise delete attempt")
			return &domain.ForbiddenError{Message: "You do not own this exercise"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "delete").
			Uint64("id", id).
			Msg("failed to delete exercise")
		return &domain.InternalServerError{Message: "Failed to delete exercise"}
	}
	return nil
}

func normalizeOptionalDescription(description *string) (*string, error) {
	if description == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*description)
	if trimmed == "" {
		return nil, &domain.ValidationError{
			Field:   "description",
			Message: "Description cannot be empty or whitespace-only",
		}
	}
	return &trimmed, nil
}

func validateRequiredEnum[T comparable](field string, fieldLabel string, value T, unknown T) error {
	if value == unknown {
		return &domain.ValidationError{
			Field:   field,
			Message: fieldLabel + " is required",
		}
	}
	return nil
}

func validateOptionalEnum[T comparable](field string, fieldLabel string, value *T, unknown T) error {
	if value != nil && *value == unknown {
		return &domain.ValidationError{
			Field:   field,
			Message: fieldLabel + " cannot be UNKNOWN",
		}
	}
	return nil
}

func toExerciseResponse(exercise *domain.Exercise) *domain.ExerciseResponse {
	return &domain.ExerciseResponse{
		Id:           domain.Id(exercise.Id),
		UserId:       helpers.DomainIdPtr(exercise.UserId),
		Title:        exercise.Title,
		Description:  exercise.Description,
		BodyPart:     exercise.BodyPart,
		ExerciseType: exercise.ExerciseType,
		Equipment:    exercise.Equipment,
		IsPublic:     exercise.IsPublic,
		CreatedAt:    exercise.CreatedAt,
		UpdatedAt:    exercise.UpdatedAt,
		DeletedAt:    exercise.DeletedAt,
	}
}
