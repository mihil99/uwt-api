// Package service provides business logic layer implementations.
package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/rs/zerolog"
)

// trackedWorkoutService is the implementation of domain.TrackedWorkoutService.
type trackedWorkoutService struct {
	db              *pgxpool.Pool
	repo            domain.TrackedWorkoutRepository
	workoutItemRepo domain.WorkoutItemRepository
	trackedItemRepo domain.TrackedWorkoutItemRepository
	logger          *zerolog.Logger
}

// NewTrackedWorkoutService creates a new tracked workout service with its dependencies.
func NewTrackedWorkoutService(
	db *pgxpool.Pool,
	repo domain.TrackedWorkoutRepository,
	workoutItemRepo domain.WorkoutItemRepository,
	trackedItemRepo domain.TrackedWorkoutItemRepository,
	logger *zerolog.Logger,
) domain.TrackedWorkoutService {
	childLogger := logger.With().Str("service", "tracked_workout").Logger()
	return &trackedWorkoutService{
		db:              db,
		repo:            repo,
		workoutItemRepo: workoutItemRepo,
		trackedItemRepo: trackedItemRepo,
		logger:          &childLogger,
	}
}

// Create starts a tracked workout.
// If workoutId is provided, template workout items are copied into tracked workout items in one transaction.
// If workoutId is not provided, an empty freestyle tracked workout is created.
func (s *trackedWorkoutService) Create(ctx context.Context, trackedWorkoutCreate *domain.TrackedWorkoutCreate) (*domain.TrackedWorkoutCreateResponse, error) {
	if trackedWorkoutCreate == nil {
		return nil, &domain.ValidationError{Field: "trackedWorkout", Message: "Tracked workout payload is required"}
	}

	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	trackedWorkout := &domain.TrackedWorkout{
		WorkoutId: toUint64Ptr(trackedWorkoutCreate.WorkoutId),
		UserId:    actorUserId,
		Status:    domain.TrackingStatusCurrent,
	}
	trackedWorkout.AsPlanned = trackedWorkout.WorkoutId != nil

	if trackedWorkout.WorkoutId == nil {
		if err := s.repo.Create(ctx, trackedWorkout); err != nil {
			s.logger.Error().
				Err(err).
				Str("operation", "create_freestyle").
				Msg("failed to create freestyle tracked workout")
			return nil, &domain.InternalServerError{Message: "Failed to create tracked workout"}
		}
		return toTrackedWorkoutCreateResponse(trackedWorkout), nil
	}

	if s.db == nil || s.workoutItemRepo == nil || s.trackedItemRepo == nil {
		s.logger.Error().
			Str("operation", "create_from_template").
			Msg("tracked workout dependencies are not configured")
		return nil, &domain.InternalServerError{Message: "Failed to create tracked workout"}
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "begin_tx").
			Msg("failed to begin tracked workout transaction")
		return nil, &domain.InternalServerError{Message: "Failed to create tracked workout"}
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	txTrackedWorkoutRepo := s.repo.WithTx(tx)
	txWorkoutItemRepo := s.workoutItemRepo.WithTx(tx)
	txTrackedItemRepo := s.trackedItemRepo.WithTx(tx)

	if err := txTrackedWorkoutRepo.Create(ctx, trackedWorkout); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: *trackedWorkout.WorkoutId}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "create_tracked_workout_tx").
			Uint64("user_id", actorUserId).
			Uint64("workout_id", *trackedWorkout.WorkoutId).
			Msg("failed to create tracked workout in transaction")
		return nil, &domain.InternalServerError{Message: "Failed to create tracked workout"}
	}

	templateItems, err := txWorkoutItemRepo.ListByWorkoutId(ctx, actorUserId, *trackedWorkout.WorkoutId, nil, nil)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: *trackedWorkout.WorkoutId}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "list_template_items_tx").
			Uint64("workout_id", *trackedWorkout.WorkoutId).
			Msg("failed to list template workout items")
		return nil, &domain.InternalServerError{Message: "Failed to create tracked workout"}
	}

	for _, templateItem := range templateItems {
		trackingInformation, err := buildInitialTrackingInformation(templateItem)
		if err != nil {
			s.logger.Error().
				Err(err).
				Str("operation", "build_tracking_information").
				Uint64("workout_item_id", templateItem.Id).
				Msg("failed to build tracked workout item information")
			return nil, &domain.InternalServerError{Message: "Failed to create tracked workout"}
		}

		trackedItem := &domain.TrackedWorkoutItem{
			TrackedWorkoutId:    trackedWorkout.Id,
			WorkoutItemId:       templateItem.Id,
			Status:              domain.TrackingStatusPlanned,
			AsPlanned:           true,
			TrackingInformation: trackingInformation,
		}
		if err := txTrackedItemRepo.Create(ctx, trackedItem); err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkoutItem, Id: templateItem.Id}
			}
			s.logger.Error().
				Err(err).
				Str("operation", "create_tracked_workout_item_tx").
				Uint64("tracked_workout_id", trackedWorkout.Id).
				Uint64("workout_item_id", templateItem.Id).
				Msg("failed to create tracked workout item")
			return nil, &domain.InternalServerError{Message: "Failed to create tracked workout"}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "commit_tx").
			Msg("failed to commit tracked workout transaction")
		return nil, &domain.InternalServerError{Message: "Failed to create tracked workout"}
	}
	committed = true

	return toTrackedWorkoutCreateResponse(trackedWorkout), nil
}

// GetById retrieves a tracked workout by ID for the current actor.
func (s *trackedWorkoutService) GetById(ctx context.Context, id uint64) (*domain.TrackedWorkoutResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	trackedWorkout, err := s.repo.GetById(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeTrackedWorkout, Id: id}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "get_by_id").
			Uint64("id", id).
			Msg("failed to retrieve tracked workout")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve tracked workout"}
	}

	if trackedWorkout.UserId != actorUserId {
		return nil, &domain.ForbiddenError{Message: "You do not own this tracked workout"}
	}

	return toTrackedWorkoutResponse(trackedWorkout), nil
}

// List retrieves tracked workouts for the current actor, optionally filtered by status.
func (s *trackedWorkoutService) List(ctx context.Context, status *domain.TrackingStatus, limit *uint, offset *uint) ([]domain.TrackedWorkoutResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	if status != nil && *status == domain.TrackingStatusUnknown {
		return nil, &domain.ValidationError{Field: "status", Message: "Status must be a valid tracking status"}
	}

	trackedWorkouts, err := s.repo.List(ctx, actorUserId, status, limit, offset)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "list").
			Uint64("user_id", actorUserId).
			Msg("failed to list tracked workouts")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve tracked workouts"}
	}

	response := make([]domain.TrackedWorkoutResponse, 0, len(trackedWorkouts))
	for _, trackedWorkout := range trackedWorkouts {
		response = append(response, *toTrackedWorkoutResponse(trackedWorkout))
	}
	return response, nil
}

// Update modifies a tracked workout for the current actor.
func (s *trackedWorkoutService) Update(ctx context.Context, id uint64, trackedWorkoutUpdate *domain.TrackedWorkoutUpdate) (*domain.TrackedWorkoutUpdateResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	if trackedWorkoutUpdate == nil || trackedWorkoutUpdate.Status == nil {
		return nil, &domain.ValidationError{Field: "status", Message: "Status is required"}
	}
	if *trackedWorkoutUpdate.Status == domain.TrackingStatusUnknown {
		return nil, &domain.ValidationError{Field: "status", Message: "Status must be a valid tracking status"}
	}

	patch := &domain.TrackedWorkoutPatch{
		Status:    trackedWorkoutUpdate.Status,
		AsPlanned: trackedWorkoutUpdate.AsPlanned,
	}
	if trackedWorkoutUpdate.Status != nil && *trackedWorkoutUpdate.Status == domain.TrackingStatusChanged && trackedWorkoutUpdate.AsPlanned == nil {
		asPlanned := false
		patch.AsPlanned = &asPlanned
	}

	updatedTrackedWorkout, err := s.repo.Update(ctx, id, actorUserId, patch)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeTrackedWorkout, Id: id}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this tracked workout"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "update").
			Uint64("id", id).
			Msg("failed to update tracked workout")
		return nil, &domain.InternalServerError{Message: "Failed to update tracked workout"}
	}

	return toTrackedWorkoutUpdateResponse(updatedTrackedWorkout), nil
}

// Delete performs a soft delete on a tracked workout for the current actor.
func (s *trackedWorkoutService) Delete(ctx context.Context, id uint64) error {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	err := s.repo.Delete(ctx, id, actorUserId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return &domain.NotFoundError{EntityType: domain.EntityTypeTrackedWorkout, Id: id}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return &domain.ForbiddenError{Message: "You do not own this tracked workout"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "delete").
			Uint64("id", id).
			Msg("failed to delete tracked workout")
		return &domain.InternalServerError{Message: "Failed to delete tracked workout"}
	}
	return nil
}

func toTrackedWorkoutCreateResponse(trackedWorkout *domain.TrackedWorkout) *domain.TrackedWorkoutCreateResponse {
	return &domain.TrackedWorkoutCreateResponse{
		Id:        domain.Id(trackedWorkout.Id),
		WorkoutId: helpers.DomainIdPtr(trackedWorkout.WorkoutId),
		UserId:    domain.Id(trackedWorkout.UserId),
		Status:    trackedWorkout.Status,
		AsPlanned: trackedWorkout.AsPlanned,
		CreatedAt: trackedWorkout.CreatedAt,
		UpdatedAt: trackedWorkout.UpdatedAt,
	}
}

func toTrackedWorkoutResponse(trackedWorkout *domain.TrackedWorkout) *domain.TrackedWorkoutResponse {
	return &domain.TrackedWorkoutResponse{
		Id:        domain.Id(trackedWorkout.Id),
		WorkoutId: helpers.DomainIdPtr(trackedWorkout.WorkoutId),
		UserId:    domain.Id(trackedWorkout.UserId),
		Status:    trackedWorkout.Status,
		AsPlanned: trackedWorkout.AsPlanned,
		CreatedAt: trackedWorkout.CreatedAt,
		UpdatedAt: trackedWorkout.UpdatedAt,
	}
}

func toTrackedWorkoutUpdateResponse(trackedWorkout *domain.TrackedWorkout) *domain.TrackedWorkoutUpdateResponse {
	return &domain.TrackedWorkoutUpdateResponse{
		Id:        domain.Id(trackedWorkout.Id),
		WorkoutId: helpers.DomainIdPtr(trackedWorkout.WorkoutId),
		UserId:    domain.Id(trackedWorkout.UserId),
		Status:    trackedWorkout.Status,
		AsPlanned: trackedWorkout.AsPlanned,
		CreatedAt: trackedWorkout.CreatedAt,
		UpdatedAt: trackedWorkout.UpdatedAt,
	}
}

func buildInitialTrackingInformation(workoutItem *domain.WorkoutItem) (json.RawMessage, error) {
	payload := map[string]any{
		"planned": map[string]any{
			"workoutItemId": workoutItem.Id,
			"exercise1Id":   workoutItem.Exercise1Id,
			"exercise2Id":   workoutItem.Exercise2Id,
			"exercise3Id":   workoutItem.Exercise3Id,
			"setsId":        workoutItem.SetsId,
			"orderIndex":    workoutItem.OrderIndex,
		},
		"actual": nil,
	}

	marshaled, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal tracking information: %w", err)
	}
	return marshaled, nil
}
