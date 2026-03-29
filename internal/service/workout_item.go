// Package service provides business logic layer implementations.
package service

import (
	"context"
	"errors"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/rs/zerolog"
)

// workoutItemService is the implementation of domain.WorkoutItemService.
type workoutItemService struct {
	repo   domain.WorkoutItemRepository
	logger *zerolog.Logger
}

// NewWorkoutItemService creates a new workout item service with the given repository.
func NewWorkoutItemService(repo domain.WorkoutItemRepository, logger *zerolog.Logger) domain.WorkoutItemService {
	childLogger := logger.With().Str("service", "workout_item").Logger()
	return &workoutItemService{
		repo:   repo,
		logger: &childLogger,
	}
}

// Create creates a workout item under a workout owned by the actor.
func (s *workoutItemService) Create(ctx context.Context, workoutId uint64, workoutItemCreate *domain.WorkoutItemCreate) (*domain.WorkoutItemResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	if workoutItemCreate == nil {
		return nil, &domain.ValidationError{Field: "workoutItem", Message: "Workout item payload is required"}
	}
	if workoutItemCreate.Exercise1Id == 0 {
		return nil, &domain.ValidationError{Field: "exercise1Id", Message: "Exercise1Id is required"}
	}
	if workoutItemCreate.SetsId == 0 {
		return nil, &domain.ValidationError{Field: "setsId", Message: "SetsId is required"}
	}
	if workoutItemCreate.OrderIndex == 0 {
		return nil, &domain.ValidationError{Field: "orderIndex", Message: "OrderIndex must be greater than 0"}
	}
	if workoutItemCreate.Exercise3Id != nil && workoutItemCreate.Exercise2Id == nil {
		return nil, &domain.ValidationError{Field: "exercise3Id", Message: "Exercise2Id is required when Exercise3Id is set"}
	}

	workoutItem := domain.WorkoutItem{
		WorkoutId:   workoutId,
		Exercise1Id: uint64(workoutItemCreate.Exercise1Id),
		Exercise2Id: toUint64Ptr(workoutItemCreate.Exercise2Id),
		Exercise3Id: toUint64Ptr(workoutItemCreate.Exercise3Id),
		OrderIndex:  workoutItemCreate.OrderIndex,
		SetsId:      uint64(workoutItemCreate.SetsId),
	}

	if err := s.repo.Create(ctx, actorUserId, &workoutItem); err != nil {
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
		}
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.ValidationError{Field: "references", Message: "Workout or related resources not found"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "create").
			Uint64("workout_id", workoutId).
			Msg("failed to create workout item")
		return nil, &domain.InternalServerError{Message: "Failed to create workout item"}
	}

	return toWorkoutItemResponse(&workoutItem), nil
}

// GetById retrieves a workout item by ID for the actor.
func (s *workoutItemService) GetById(ctx context.Context, id uint64) (*domain.WorkoutItemResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	workoutItem, err := s.repo.GetById(ctx, actorUserId, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkoutItem, Id: id}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this workout item"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "get_by_id").
			Uint64("id", id).
			Msg("failed to retrieve workout item")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve workout item"}
	}

	return toWorkoutItemResponse(workoutItem), nil
}

// ListByWorkoutId retrieves workout items by workout ID for the actor.
func (s *workoutItemService) ListByWorkoutId(ctx context.Context, workoutId uint64, limit *uint, offset *uint) ([]domain.WorkoutItemResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	workoutItems, err := s.repo.ListByWorkoutId(ctx, actorUserId, workoutId, limit, offset)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: workoutId}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "list_by_workout_id").
			Uint64("workout_id", workoutId).
			Msg("failed to list workout items")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve workout items"}
	}

	response := make([]domain.WorkoutItemResponse, 0, len(workoutItems))
	for _, workoutItem := range workoutItems {
		response = append(response, *toWorkoutItemResponse(workoutItem))
	}
	return response, nil
}

// Update updates a workout item for the actor.
func (s *workoutItemService) Update(ctx context.Context, id uint64, workoutItemUpdate *domain.WorkoutItemUpdate) (*domain.WorkoutItemResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	if workoutItemUpdate == nil {
		return nil, &domain.ValidationError{Field: "workoutItem", Message: "Workout item payload is required"}
	}
	if workoutItemUpdate.Exercise1Id != nil && *workoutItemUpdate.Exercise1Id == 0 {
		return nil, &domain.ValidationError{Field: "exercise1Id", Message: "Exercise1Id must be greater than 0"}
	}
	if workoutItemUpdate.SetsId != nil && *workoutItemUpdate.SetsId == 0 {
		return nil, &domain.ValidationError{Field: "setsId", Message: "SetsId must be greater than 0"}
	}
	if workoutItemUpdate.OrderIndex != nil && *workoutItemUpdate.OrderIndex == 0 {
		return nil, &domain.ValidationError{Field: "orderIndex", Message: "OrderIndex must be greater than 0"}
	}

	patch := &domain.WorkoutItemPatch{
		Exercise1Id: toUint64Ptr(workoutItemUpdate.Exercise1Id),
		Exercise2Id: toUint64Ptr(workoutItemUpdate.Exercise2Id),
		Exercise3Id: toUint64Ptr(workoutItemUpdate.Exercise3Id),
		OrderIndex:  workoutItemUpdate.OrderIndex,
		SetsId:      toUint64Ptr(workoutItemUpdate.SetsId),
	}

	workoutItem, err := s.repo.Update(ctx, actorUserId, id, patch)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkoutItem, Id: id}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this workout item"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "update").
			Uint64("id", id).
			Msg("failed to update workout item")
		return nil, &domain.InternalServerError{Message: "Failed to update workout item"}
	}

	return toWorkoutItemResponse(workoutItem), nil
}

// Delete performs a soft delete on a workout item for the actor.
func (s *workoutItemService) Delete(ctx context.Context, id uint64) error {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	if err := s.repo.Delete(ctx, actorUserId, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return &domain.NotFoundError{EntityType: domain.EntityTypeWorkoutItem, Id: id}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return &domain.ForbiddenError{Message: "You do not own this workout item"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "delete").
			Uint64("id", id).
			Msg("failed to delete workout item")
		return &domain.InternalServerError{Message: "Failed to delete workout item"}
	}

	return nil
}

func toWorkoutItemResponse(workoutItem *domain.WorkoutItem) *domain.WorkoutItemResponse {
	return &domain.WorkoutItemResponse{
		Id:          domain.Id(workoutItem.Id),
		WorkoutId:   domain.Id(workoutItem.WorkoutId),
		Exercise1Id: domain.Id(workoutItem.Exercise1Id),
		Exercise2Id: helpers.DomainIdPtr(workoutItem.Exercise2Id),
		Exercise3Id: helpers.DomainIdPtr(workoutItem.Exercise3Id),
		OrderIndex:  workoutItem.OrderIndex,
		SetsId:      domain.Id(workoutItem.SetsId),
		CreatedAt:   workoutItem.CreatedAt,
		UpdatedAt:   workoutItem.UpdatedAt,
	}
}

func toUint64Ptr(id *domain.Id) *uint64 {
	if id == nil {
		return nil
	}
	value := uint64(*id)
	return &value
}
