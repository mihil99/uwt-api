package service

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/rs/zerolog"
)

type trackedWorkoutItemService struct {
	repo               domain.TrackedWorkoutItemRepository
	trackedWorkoutRepo domain.TrackedWorkoutRepository
	workoutItemRepo    domain.WorkoutItemRepository
	logger             *zerolog.Logger
}

// NewTrackedWorkoutItemService creates a service for tracked workout item operations.
func NewTrackedWorkoutItemService(
	repo domain.TrackedWorkoutItemRepository,
	trackedWorkoutRepo domain.TrackedWorkoutRepository,
	workoutItemRepo domain.WorkoutItemRepository,
	logger *zerolog.Logger,
) domain.TrackedWorkoutItemService {
	childLogger := logger.With().Str("service", "tracked_workout_item").Logger()
	return &trackedWorkoutItemService{
		repo:               repo,
		trackedWorkoutRepo: trackedWorkoutRepo,
		workoutItemRepo:    workoutItemRepo,
		logger:             &childLogger,
	}
}

// Create adds a tracked item to an owned tracked workout.
func (s *trackedWorkoutItemService) Create(ctx context.Context, trackedWorkoutId uint64, create *domain.TrackedWorkoutItemCreate) (*domain.TrackedWorkoutItemCreateResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}
	if create == nil {
		return nil, &domain.ValidationError{Field: "trackedWorkoutItem", Message: "Tracked workout item payload is required"}
	}
	if create.WorkoutItemId == 0 {
		return nil, &domain.ValidationError{Field: "workoutItemId", Message: "WorkoutItemId is required"}
	}

	if _, err := s.requireTrackedWorkoutOwnership(ctx, trackedWorkoutId, actorUserId); err != nil {
		return nil, err
	}
	if _, err := s.workoutItemRepo.GetById(ctx, actorUserId, uint64(create.WorkoutItemId)); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkoutItem, Id: uint64(create.WorkoutItemId)}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this workout item"}
		}
		s.logger.Error().Err(err).Str("operation", "get_workout_item_for_create").Msg("failed to validate workout item")
		return nil, &domain.InternalServerError{Message: "Failed to create tracked workout item"}
	}

	status := create.Status
	if status == domain.TrackingStatusUnknown {
		status = domain.TrackingStatusPlanned
	}
	trackingInformation, err := normalizeTrackingInformation(create.TrackingInformation, true)
	if err != nil {
		return nil, err
	}

	item := &domain.TrackedWorkoutItem{
		TrackedWorkoutId:    trackedWorkoutId,
		WorkoutItemId:       uint64(create.WorkoutItemId),
		Status:              status,
		AsPlanned:           false,
		TrackingInformation: trackingInformation,
	}
	if err := s.repo.Create(ctx, item); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.ValidationError{Field: "references", Message: "Tracked workout or workout item not found"}
		}
		s.logger.Error().Err(err).Str("operation", "create").Msg("failed to create tracked workout item")
		return nil, &domain.InternalServerError{Message: "Failed to create tracked workout item"}
	}
	return toTrackedWorkoutItemCreateResponse(item), nil
}

// GetById retrieves an owned tracked workout item.
func (s *trackedWorkoutItemService) GetById(ctx context.Context, id uint64) (*domain.TrackedWorkoutItemResponse, error) {
	item, _, err := s.requireTrackedWorkoutItemOwnership(ctx, id)
	if err != nil {
		return nil, err
	}
	return toTrackedWorkoutItemResponse(item), nil
}

// List returns tracked workout items owned by the authenticated user.
func (s *trackedWorkoutItemService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.TrackedWorkoutItemResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	items, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		s.logger.Error().Err(err).Str("operation", "list").Msg("failed to list tracked workout items")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve tracked workout items"}
	}

	response := make([]domain.TrackedWorkoutItemResponse, 0, len(items))
	for _, item := range items {
		trackedWorkout, err := s.trackedWorkoutRepo.GetById(ctx, item.TrackedWorkoutId)
		if err != nil {
			s.logger.Error().Err(err).Str("operation", "load_parent_for_list").Uint64("tracked_workout_id", item.TrackedWorkoutId).Msg("failed to load tracked workout")
			return nil, &domain.InternalServerError{Message: "Failed to retrieve tracked workout items"}
		}
		if trackedWorkout.UserId == actorUserId {
			response = append(response, *toTrackedWorkoutItemResponse(item))
		}
	}
	return response, nil
}

// ListByTrackedWorkoutId returns items for one owned tracked workout.
func (s *trackedWorkoutItemService) ListByTrackedWorkoutId(ctx context.Context, trackedWorkoutId uint64, limit *uint, offset *uint) ([]domain.TrackedWorkoutItemResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}
	if _, err := s.requireTrackedWorkoutOwnership(ctx, trackedWorkoutId, actorUserId); err != nil {
		return nil, err
	}

	items, err := s.repo.ListByTrackedWorkoutId(ctx, trackedWorkoutId, limit, offset)
	if err != nil {
		s.logger.Error().Err(err).Str("operation", "list_by_tracked_workout").Uint64("tracked_workout_id", trackedWorkoutId).Msg("failed to list tracked workout items")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve tracked workout items"}
	}

	response := make([]domain.TrackedWorkoutItemResponse, 0, len(items))
	for _, item := range items {
		response = append(response, *toTrackedWorkoutItemResponse(item))
	}
	return response, nil
}

// Update changes status and/or tracking information on an owned tracked item.
func (s *trackedWorkoutItemService) Update(ctx context.Context, id uint64, update *domain.TrackedWorkoutItemUpdate) (*domain.TrackedWorkoutItemUpdateResponse, error) {
	if update == nil {
		return nil, &domain.ValidationError{Field: "trackedWorkoutItem", Message: "Tracked workout item payload is required"}
	}
	if _, _, err := s.requireTrackedWorkoutItemOwnership(ctx, id); err != nil {
		return nil, err
	}

	patch := &domain.TrackedWorkoutItemPatch{
		Status:    update.Status,
		AsPlanned: update.AsPlanned,
	}
	if update.Status != nil && *update.Status == domain.TrackingStatusUnknown {
		return nil, &domain.ValidationError{Field: "status", Message: "Status must be a valid tracking status"}
	}
	if update.Status != nil && *update.Status == domain.TrackingStatusChanged && update.AsPlanned == nil {
		asPlanned := false
		patch.AsPlanned = &asPlanned
	}
	if update.TrackingInformation != nil {
		trackingInformation, err := normalizeTrackingInformation(*update.TrackingInformation, false)
		if err != nil {
			return nil, err
		}
		patch.TrackingInformation = &trackingInformation
		if patch.Status == nil {
			changed := domain.TrackingStatusChanged
			patch.Status = &changed
		}
		if patch.AsPlanned == nil {
			asPlanned := false
			patch.AsPlanned = &asPlanned
		}
	}
	if patch.Status == nil && patch.TrackingInformation == nil {
		return nil, &domain.ValidationError{Field: "trackedWorkoutItem", Message: "At least one field is required"}
	}

	updated, err := s.repo.Update(ctx, id, patch)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeTrackedWorkoutItem, Id: id}
		}
		s.logger.Error().Err(err).Str("operation", "update").Uint64("id", id).Msg("failed to update tracked workout item")
		return nil, &domain.InternalServerError{Message: "Failed to update tracked workout item"}
	}
	return toTrackedWorkoutItemUpdateResponse(updated), nil
}

// Delete soft-deletes an owned tracked item.
func (s *trackedWorkoutItemService) Delete(ctx context.Context, id uint64) error {
	if _, _, err := s.requireTrackedWorkoutItemOwnership(ctx, id); err != nil {
		return err
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return &domain.NotFoundError{EntityType: domain.EntityTypeTrackedWorkoutItem, Id: id}
		}
		s.logger.Error().Err(err).Str("operation", "delete").Uint64("id", id).Msg("failed to delete tracked workout item")
		return &domain.InternalServerError{Message: "Failed to delete tracked workout item"}
	}
	return nil
}

func (s *trackedWorkoutItemService) requireTrackedWorkoutItemOwnership(ctx context.Context, itemId uint64) (*domain.TrackedWorkoutItem, *domain.TrackedWorkout, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}
	item, err := s.repo.GetById(ctx, itemId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, &domain.NotFoundError{EntityType: domain.EntityTypeTrackedWorkoutItem, Id: itemId}
		}
		s.logger.Error().Err(err).Str("operation", "get_by_id_for_ownership").Uint64("id", itemId).Msg("failed to retrieve tracked workout item")
		return nil, nil, &domain.InternalServerError{Message: "Failed to retrieve tracked workout item"}
	}
	trackedWorkout, err := s.requireTrackedWorkoutOwnership(ctx, item.TrackedWorkoutId, actorUserId)
	if err != nil {
		return nil, nil, err
	}
	return item, trackedWorkout, nil
}

func (s *trackedWorkoutItemService) requireTrackedWorkoutOwnership(ctx context.Context, trackedWorkoutId uint64, actorUserId uint64) (*domain.TrackedWorkout, error) {
	trackedWorkout, err := s.trackedWorkoutRepo.GetById(ctx, trackedWorkoutId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeTrackedWorkout, Id: trackedWorkoutId}
		}
		s.logger.Error().Err(err).Str("operation", "get_parent_for_ownership").Uint64("tracked_workout_id", trackedWorkoutId).Msg("failed to retrieve tracked workout")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve tracked workout item"}
	}
	if trackedWorkout.UserId != actorUserId {
		return nil, &domain.ForbiddenError{Message: "You do not own this tracked workout"}
	}
	return trackedWorkout, nil
}

func normalizeTrackingInformation(raw json.RawMessage, allowDefault bool) (json.RawMessage, error) {
	if len(raw) == 0 {
		if allowDefault {
			return json.RawMessage(`{"planned":null,"actual":null}`), nil
		}
		return nil, &domain.ValidationError{Field: "trackingInformation", Message: "Tracking information is required"}
	}
	if !json.Valid(raw) {
		return nil, &domain.ValidationError{Field: "trackingInformation", Message: "Tracking information must be valid JSON"}
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil || object == nil {
		return nil, &domain.ValidationError{Field: "trackingInformation", Message: "Tracking information must be an object"}
	}
	if _, ok := object["planned"]; !ok {
		return nil, &domain.ValidationError{Field: "trackingInformation", Message: "Tracking information must include planned"}
	}
	if _, ok := object["actual"]; !ok {
		return nil, &domain.ValidationError{Field: "trackingInformation", Message: "Tracking information must include actual"}
	}
	return raw, nil
}

func toTrackedWorkoutItemCreateResponse(item *domain.TrackedWorkoutItem) *domain.TrackedWorkoutItemCreateResponse {
	return &domain.TrackedWorkoutItemCreateResponse{
		Id:                  domain.Id(item.Id),
		TrackedWorkoutId:    domain.Id(item.TrackedWorkoutId),
		WorkoutItemId:       domain.Id(item.WorkoutItemId),
		Status:              item.Status,
		AsPlanned:           item.AsPlanned,
		TrackingInformation: item.TrackingInformation,
		CreatedAt:           item.CreatedAt,
		UpdatedAt:           item.UpdatedAt,
	}
}

func toTrackedWorkoutItemResponse(item *domain.TrackedWorkoutItem) *domain.TrackedWorkoutItemResponse {
	return &domain.TrackedWorkoutItemResponse{
		Id:                  domain.Id(item.Id),
		TrackedWorkoutId:    domain.Id(item.TrackedWorkoutId),
		WorkoutItemId:       domain.Id(item.WorkoutItemId),
		Status:              item.Status,
		AsPlanned:           item.AsPlanned,
		TrackingInformation: item.TrackingInformation,
		CreatedAt:           item.CreatedAt,
		UpdatedAt:           item.UpdatedAt,
	}
}

func toTrackedWorkoutItemUpdateResponse(item *domain.TrackedWorkoutItem) *domain.TrackedWorkoutItemUpdateResponse {
	return &domain.TrackedWorkoutItemUpdateResponse{
		Id:                  domain.Id(item.Id),
		TrackedWorkoutId:    domain.Id(item.TrackedWorkoutId),
		WorkoutItemId:       domain.Id(item.WorkoutItemId),
		Status:              item.Status,
		AsPlanned:           item.AsPlanned,
		TrackingInformation: item.TrackingInformation,
		CreatedAt:           item.CreatedAt,
		UpdatedAt:           item.UpdatedAt,
	}
}
