// Package service provides business logic layer implementations.
package service

import (
	"context"
	"errors"
	"strings"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/rs/zerolog"
)

// workoutService is the implementation of domain.WorkoutService.
// Handles workout business logic including validation and ownership checks.
type workoutService struct {
	repo   domain.WorkoutRepository
	logger *zerolog.Logger
}

// NewWorkoutService creates a new workout service with the given repository.
func NewWorkoutService(repo domain.WorkoutRepository, logger *zerolog.Logger) domain.WorkoutService {
	childLogger := logger.With().Str("service", "workout").Logger()
	return &workoutService{
		repo:   repo,
		logger: &childLogger,
	}
}

// Create creates a new workout.
// Validates and trims the title before creation.
// Returns error if title is empty or creation fails.
func (s *workoutService) Create(ctx context.Context, workoutCreate *domain.WorkoutCreate) (*domain.WorkoutResponse, error) {
	title := strings.TrimSpace(workoutCreate.Title)
	if title == "" {
		s.logger.Info().Msg("workoutCreate.Title is empty")
		return nil, &domain.ValidationError{Field: "title", Message: "Title is required"}
	}

	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	workout := domain.Workout{
		UserId: actorUserId,
		Title:  title,
	}
	if err := s.repo.Create(ctx, &workout); err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "create").
			Str("title", workout.Title).
			Msg("failed to create workout")
		return nil, &domain.InternalServerError{Message: "Failed to create workout"}
	}

	response := toWorkoutResponse(&workout)
	return response, nil
}

// GetById retrieves a workout by ID.
// Returns error if workout not found or actor is not the owner.
func (s *workoutService) GetById(ctx context.Context, id uint64) (*domain.WorkoutResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	workout, err := s.repo.GetById(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.logger.Info().
				Uint64("id", id).
				Msg("workout not found")
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: id}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "get_by_id").
			Uint64("id", id).
			Msg("failed to retrieve workout")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve workout"}
	}

	if workout.UserId != actorUserId {
		s.logger.Warn().
			Uint64("id", id).
			Uint64("actor_user_id", actorUserId).
			Uint64("owner_id", workout.UserId).
			Msg("forbidden workout retrieval attempt")
		return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
	}

	response := toWorkoutResponse(workout)
	return response, nil
}

// List retrieves a paginated list of workouts.
// Returns only workouts owned by the authenticated actor.
func (s *workoutService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.WorkoutResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	workouts, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "list").
			Msg("failed to retrieve workouts")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve workouts"}
	}

	responses := make([]domain.WorkoutResponse, 0, len(workouts))
	for _, workout := range workouts {
		if workout.UserId != actorUserId {
			continue
		}
		responses = append(responses, *toWorkoutResponse(workout))
	}
	return responses, nil
}

// Update modifies an existing workout.
// Validates and trims the title if provided.
// Returns error if title is empty or update fails.
func (s *workoutService) Update(ctx context.Context, id uint64, workoutUpdate *domain.WorkoutUpdate) (*domain.WorkoutResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	if workoutUpdate.Title != nil {
		*workoutUpdate.Title = strings.TrimSpace(*workoutUpdate.Title)
		if *workoutUpdate.Title == "" {
			s.logger.Info().Msg("workoutUpdate.Title is empty")
			return nil, &domain.ValidationError{Field: "title", Message: "Title cannot be empty"}
		}
	}

	patch := &domain.WorkoutPatch{
		Title: workoutUpdate.Title,
	}
	workout, err := s.repo.Update(ctx, id, actorUserId, patch)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.logger.Info().
				Uint64("id", id).
				Msg("workout not found for update")
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: id}
		}
		if errors.Is(err, repository.ErrForbidden) {
			s.logger.Warn().
				Uint64("id", id).
				Uint64("actor_user_id", actorUserId).
				Msg("forbidden workout update attempt")
			return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "update").
			Uint64("id", id).
			Msg("failed to update workout")
		return nil, &domain.InternalServerError{Message: "Failed to update workout"}
	}

	response := toWorkoutResponse(workout)
	return response, nil
}

// Delete performs a soft delete on a workout.
// Returns error if workout not found or deletion fails.
func (s *workoutService) Delete(ctx context.Context, id uint64) error {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	err := s.repo.Delete(ctx, id, actorUserId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			s.logger.Info().
				Uint64("id", id).
				Msg("workout not found for deletion")
			return &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: id}
		}
		if errors.Is(err, repository.ErrForbidden) {
			s.logger.Warn().
				Uint64("id", id).
				Uint64("actor_user_id", actorUserId).
				Msg("forbidden workout delete attempt")
			return &domain.ForbiddenError{Message: "You do not own this workout"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "delete").
			Uint64("id", id).
			Msg("failed to delete workout")
		return &domain.InternalServerError{Message: "Failed to delete workout"}
	}
	return nil
}

func toWorkoutResponse(workout *domain.Workout) *domain.WorkoutResponse {
	return &domain.WorkoutResponse{
		Id:        domain.Id(workout.Id),
		UserId:    domain.Id(workout.UserId),
		Title:     workout.Title,
		CreatedAt: workout.CreatedAt,
		UpdatedAt: workout.UpdatedAt,
		DeletedAt: workout.DeletedAt,
	}
}
