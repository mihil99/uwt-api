// Package service provides business logic layer implementations.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/rs/zerolog"
)

// workoutService is the implementation of domain.WorkoutService.
// Handles workout business logic including validation and ownership checks.
type workoutService struct {
	db              *pgxpool.Pool
	repo            domain.WorkoutRepository
	workoutItemRepo domain.WorkoutItemRepository
	setRepo         domain.SetRepository
	logger          *zerolog.Logger
}

// NewWorkoutService creates a new workout service with the given repository.
func NewWorkoutService(
	db *pgxpool.Pool,
	repo domain.WorkoutRepository,
	workoutItemRepo domain.WorkoutItemRepository,
	setRepo domain.SetRepository,
	logger *zerolog.Logger,
) domain.WorkoutService {
	childLogger := logger.With().Str("service", "workout").Logger()
	return &workoutService{
		db:              db,
		repo:            repo,
		workoutItemRepo: workoutItemRepo,
		setRepo:         setRepo,
		logger:          &childLogger,
	}
}

// Create creates a new workout.
// Validates and trims the title before creation.
// Returns error if title is empty or creation fails.
func (s *workoutService) Create(ctx context.Context, workoutCreate *domain.WorkoutCreate) (*domain.WorkoutResponse, error) {
	if workoutCreate == nil {
		return nil, &domain.ValidationError{Field: "workout", Message: "Workout payload is required"}
	}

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
		UserId:   actorUserId,
		Title:    title,
		IsPublic: workoutCreate.IsPublic,
	}

	if len(workoutCreate.Items) == 0 {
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

	if s.db == nil || s.workoutItemRepo == nil || s.setRepo == nil {
		s.logger.Error().
			Str("operation", "create_atomic").
			Msg("atomic workout dependencies are not configured")
		return nil, &domain.InternalServerError{Message: "Failed to create workout"}
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "begin_tx").
			Msg("failed to begin workout creation transaction")
		return nil, &domain.InternalServerError{Message: "Failed to create workout"}
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	txWorkoutRepo := s.repo.WithTx(tx)
	txWorkoutItemRepo := s.workoutItemRepo.WithTx(tx)
	txSetRepo := s.setRepo.WithTx(tx)

	if err := txWorkoutRepo.Create(ctx, &workout); err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "create_workout_tx").
			Str("title", workout.Title).
			Msg("failed to create workout in transaction")
		return nil, &domain.InternalServerError{Message: "Failed to create workout"}
	}

	items := make([]domain.WorkoutItemResponse, 0, len(workoutCreate.Items))
	for i, item := range workoutCreate.Items {
		createdItem, createErr := s.createWorkoutItemInTx(ctx, actorUserId, workout.Id, i, &item, txWorkoutItemRepo, txSetRepo)
		if createErr != nil {
			return nil, createErr
		}
		items = append(items, *createdItem)
	}

	if err := tx.Commit(ctx); err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "commit_tx").
			Msg("failed to commit workout creation transaction")
		return nil, &domain.InternalServerError{Message: "Failed to create workout"}
	}
	committed = true

	response := toWorkoutResponse(&workout)
	response.Items = items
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

	items, err := s.buildWorkoutItemResponses(ctx, actorUserId, workout.Id)
	if err != nil {
		return nil, err
	}

	response := toWorkoutResponse(workout)
	response.Items = items
	return response, nil
}

// List retrieves a paginated list of workouts.
// Returns only workouts owned by the authenticated actor.
func (s *workoutService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.WorkoutResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	workouts, err := s.repo.ListByOwner(ctx, actorUserId, nil, limit, offset)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "list").
			Msg("failed to retrieve workouts")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve workouts"}
	}

	responses := make([]domain.WorkoutResponse, 0, len(workouts))
	for _, workout := range workouts {
		responses = append(responses, *toWorkoutResponse(workout))
	}
	return responses, nil
}

// ListByVisibility retrieves actor-owned workouts filtered by public/private visibility.
func (s *workoutService) ListByVisibility(ctx context.Context, isPublic bool, limit *uint, offset *uint) ([]domain.WorkoutResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	workouts, err := s.repo.ListByOwner(ctx, actorUserId, &isPublic, limit, offset)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "list_by_visibility").
			Bool("is_public", isPublic).
			Msg("failed to retrieve workouts")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve workouts"}
	}

	responses := make([]domain.WorkoutResponse, 0, len(workouts))
	for _, workout := range workouts {
		responses = append(responses, *toWorkoutResponse(workout))
	}
	return responses, nil
}

// ListPublic retrieves public workouts for discovery.
func (s *workoutService) ListPublic(ctx context.Context, limit *uint, offset *uint) ([]domain.WorkoutResponse, error) {
	workouts, err := s.repo.ListPublic(ctx, limit, offset)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "list_public").
			Msg("failed to retrieve public workouts")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve public workouts"}
	}

	responses := make([]domain.WorkoutResponse, 0, len(workouts))
	for _, workout := range workouts {
		responses = append(responses, *toWorkoutResponse(workout))
	}
	return responses, nil
}

// Copy duplicates an owned or public workout into the actor's private library.
func (s *workoutService) Copy(ctx context.Context, id uint64) (*domain.WorkoutResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}
	if s.db == nil || s.workoutItemRepo == nil || s.setRepo == nil {
		s.logger.Error().
			Str("operation", "copy").
			Msg("workout copy dependencies are not configured")
		return nil, &domain.InternalServerError{Message: "Failed to copy workout"}
	}

	sourceWorkout, err := s.repo.GetById(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: id}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "copy_get_source").
			Uint64("id", id).
			Msg("failed to load source workout")
		return nil, &domain.InternalServerError{Message: "Failed to copy workout"}
	}
	if sourceWorkout.UserId != actorUserId && !sourceWorkout.IsPublic {
		return nil, &domain.ForbiddenError{Message: "You do not have access to copy this workout"}
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "copy_begin_tx").
			Msg("failed to begin workout copy transaction")
		return nil, &domain.InternalServerError{Message: "Failed to copy workout"}
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	txWorkoutRepo := s.repo.WithTx(tx)
	txWorkoutItemRepo := s.workoutItemRepo.WithTx(tx)
	txSetRepo := s.setRepo.WithTx(tx)

	itemLimit := uint(255)
	sourceItems, err := txWorkoutItemRepo.ListByWorkoutId(ctx, actorUserId, id, &itemLimit, nil)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: id}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not have access to copy this workout"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "copy_list_items").
			Uint64("id", id).
			Msg("failed to load source workout items")
		return nil, &domain.InternalServerError{Message: "Failed to copy workout"}
	}

	copiedWorkout := domain.Workout{
		UserId:   actorUserId,
		Title:    sourceWorkout.Title,
		IsPublic: false,
	}
	if err := txWorkoutRepo.Create(ctx, &copiedWorkout); err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "copy_create_workout").
			Uint64("source_workout_id", id).
			Msg("failed to create copied workout")
		return nil, &domain.InternalServerError{Message: "Failed to copy workout"}
	}

	copiedItems := make([]domain.WorkoutItemResponse, 0, len(sourceItems))
	for _, sourceItem := range sourceItems {
		sourceSet, err := txSetRepo.GetById(ctx, sourceItem.SetsId)
		if err != nil {
			s.logger.Error().
				Err(err).
				Str("operation", "copy_get_set").
				Uint64("set_id", sourceItem.SetsId).
				Msg("failed to load source set")
			return nil, &domain.InternalServerError{Message: "Failed to copy workout"}
		}

		copiedSet := domain.Set{SetInformationId: sourceSet.SetInformationId}
		if err := txSetRepo.Create(ctx, &copiedSet); err != nil {
			s.logger.Error().
				Err(err).
				Str("operation", "copy_create_set").
				Uint64("source_set_id", sourceItem.SetsId).
				Msg("failed to create copied set")
			return nil, &domain.InternalServerError{Message: "Failed to copy workout"}
		}

		copiedItem := domain.WorkoutItem{
			WorkoutId:   copiedWorkout.Id,
			Exercise1Id: sourceItem.Exercise1Id,
			Exercise2Id: sourceItem.Exercise2Id,
			Exercise3Id: sourceItem.Exercise3Id,
			OrderIndex:  sourceItem.OrderIndex,
			SetsId:      copiedSet.Id,
		}
		if err := txWorkoutItemRepo.Create(ctx, actorUserId, &copiedItem); err != nil {
			s.logger.Error().
				Err(err).
				Str("operation", "copy_create_item").
				Uint64("source_item_id", sourceItem.Id).
				Msg("failed to create copied workout item")
			return nil, &domain.InternalServerError{Message: "Failed to copy workout"}
		}

		loadedCopiedSet, err := txSetRepo.GetById(ctx, copiedSet.Id)
		if err != nil {
			s.logger.Error().
				Err(err).
				Str("operation", "copy_get_copied_set").
				Uint64("set_id", copiedSet.Id).
				Msg("failed to load copied set")
			return nil, &domain.InternalServerError{Message: "Failed to copy workout"}
		}

		itemResponse := toWorkoutItemResponse(&copiedItem)
		itemResponse.Set = toSetResponse(loadedCopiedSet)
		copiedItems = append(copiedItems, *itemResponse)
	}

	if err := tx.Commit(ctx); err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "copy_commit_tx").
			Msg("failed to commit workout copy transaction")
		return nil, &domain.InternalServerError{Message: "Failed to copy workout"}
	}
	committed = true

	response := toWorkoutResponse(&copiedWorkout)
	response.Items = copiedItems
	return response, nil
}

// ReorderItems updates a workout's item order in one transaction.
func (s *workoutService) ReorderItems(ctx context.Context, workoutId uint64, itemIds []domain.Id) ([]domain.WorkoutItemResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}
	if len(itemIds) == 0 {
		return nil, &domain.ValidationError{Field: "itemIds", Message: "ItemIds must contain at least one item"}
	}
	if len(itemIds) > 255 {
		return nil, &domain.ValidationError{Field: "itemIds", Message: "A workout can reorder at most 255 items"}
	}
	if s.db == nil || s.workoutItemRepo == nil {
		s.logger.Error().
			Str("operation", "reorder_items").
			Msg("workout reorder dependencies are not configured")
		return nil, &domain.InternalServerError{Message: "Failed to reorder workout items"}
	}

	workout, err := s.repo.GetById(ctx, workoutId)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: workoutId}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "reorder_get_workout").
			Uint64("workout_id", workoutId).
			Msg("failed to load workout before reorder")
		return nil, &domain.InternalServerError{Message: "Failed to reorder workout items"}
	}
	if workout.UserId != actorUserId {
		return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
	}

	seen := make(map[uint64]struct{}, len(itemIds))
	itemIdValues := make([]uint64, 0, len(itemIds))
	for _, itemId := range itemIds {
		rawItemId := uint64(itemId)
		if rawItemId == 0 {
			return nil, &domain.ValidationError{Field: "itemIds", Message: "ItemIds must be valid workout item IDs"}
		}
		if _, exists := seen[rawItemId]; exists {
			return nil, &domain.ValidationError{Field: "itemIds", Message: "ItemIds must not contain duplicates"}
		}
		seen[rawItemId] = struct{}{}
		itemIdValues = append(itemIdValues, rawItemId)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "reorder_begin_tx").
			Msg("failed to begin workout reorder transaction")
		return nil, &domain.InternalServerError{Message: "Failed to reorder workout items"}
	}

	committed := false
	defer func() {
		if !committed {
			_ = tx.Rollback(ctx)
		}
	}()

	txWorkoutItemRepo := s.workoutItemRepo.WithTx(tx)
	itemLimit := uint(255)
	currentItems, err := txWorkoutItemRepo.ListByWorkoutId(ctx, actorUserId, workoutId, &itemLimit, nil)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: workoutId}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "reorder_list_items").
			Uint64("workout_id", workoutId).
			Msg("failed to list current workout items")
		return nil, &domain.InternalServerError{Message: "Failed to reorder workout items"}
	}

	currentById := make(map[uint64]struct{}, len(currentItems))
	for _, currentItem := range currentItems {
		currentById[currentItem.Id] = struct{}{}
	}
	if len(itemIdValues) != len(currentById) {
		return nil, &domain.ValidationError{Field: "itemIds", Message: "ItemIds must include every active workout item exactly once"}
	}
	for _, itemId := range itemIdValues {
		if _, exists := currentById[itemId]; !exists {
			return nil, &domain.ValidationError{Field: "itemIds", Message: "ItemIds must belong to the workout"}
		}
	}

	reorderedItems := make([]domain.WorkoutItemResponse, 0, len(itemIdValues))
	for index, itemId := range itemIdValues {
		orderIndex := uint8(index + 1)
		updatedItem, err := txWorkoutItemRepo.Update(ctx, actorUserId, itemId, &domain.WorkoutItemPatch{
			OrderIndex: &orderIndex,
		})
		if err != nil {
			s.logger.Error().
				Err(err).
				Str("operation", "reorder_update_item").
				Uint64("workout_item_id", itemId).
				Msg("failed to update workout item order")
			return nil, &domain.InternalServerError{Message: "Failed to reorder workout items"}
		}
		reorderedItems = append(reorderedItems, *toWorkoutItemResponse(updatedItem))
	}

	if err := tx.Commit(ctx); err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "reorder_commit_tx").
			Msg("failed to commit workout reorder transaction")
		return nil, &domain.InternalServerError{Message: "Failed to reorder workout items"}
	}
	committed = true

	return reorderedItems, nil
}

// Update modifies an existing workout.
// Validates and trims the title if provided.
// Returns error if title is empty or update fails.
func (s *workoutService) Update(ctx context.Context, id uint64, workoutUpdate *domain.WorkoutUpdate) (*domain.WorkoutResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}
	if workoutUpdate == nil {
		return nil, &domain.ValidationError{Field: "workout", Message: "Workout payload is required"}
	}

	if workoutUpdate.Title != nil {
		*workoutUpdate.Title = strings.TrimSpace(*workoutUpdate.Title)
		if *workoutUpdate.Title == "" {
			s.logger.Info().Msg("workoutUpdate.Title is empty")
			return nil, &domain.ValidationError{Field: "title", Message: "Title cannot be empty"}
		}
	}

	patch := &domain.WorkoutPatch{
		Title:    workoutUpdate.Title,
		IsPublic: workoutUpdate.IsPublic,
	}

	if workoutUpdate.Items != nil {
		if s.db == nil || s.workoutItemRepo == nil || s.setRepo == nil {
			s.logger.Error().
				Str("operation", "update_atomic").
				Msg("atomic workout update dependencies are not configured")
			return nil, &domain.InternalServerError{Message: "Failed to update workout"}
		}

		tx, err := s.db.Begin(ctx)
		if err != nil {
			s.logger.Error().
				Err(err).
				Str("operation", "begin_update_tx").
				Msg("failed to begin workout update transaction")
			return nil, &domain.InternalServerError{Message: "Failed to update workout"}
		}

		committed := false
		defer func() {
			if !committed {
				_ = tx.Rollback(ctx)
			}
		}()

		txWorkoutRepo := s.repo.WithTx(tx)
		txWorkoutItemRepo := s.workoutItemRepo.WithTx(tx)
		txSetRepo := s.setRepo.WithTx(tx)

		workout, err := txWorkoutRepo.Update(ctx, id, actorUserId, patch)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: id}
			}
			if errors.Is(err, repository.ErrForbidden) {
				return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
			}
			s.logger.Error().
				Err(err).
				Str("operation", "update_workout_tx").
				Uint64("id", id).
				Msg("failed to update workout in transaction")
			return nil, &domain.InternalServerError{Message: "Failed to update workout"}
		}

		existingItems, err := txWorkoutItemRepo.ListByWorkoutId(ctx, actorUserId, id, nil, nil)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: id}
			}
			if errors.Is(err, repository.ErrForbidden) {
				return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
			}
			s.logger.Error().
				Err(err).
				Str("operation", "list_workout_items_tx").
				Uint64("id", id).
				Msg("failed to list workout items in transaction")
			return nil, &domain.InternalServerError{Message: "Failed to update workout"}
		}

		for _, existingItem := range existingItems {
			if err := txWorkoutItemRepo.Delete(ctx, actorUserId, existingItem.Id); err != nil {
				s.logger.Error().
					Err(err).
					Str("operation", "delete_workout_item_tx").
					Uint64("id", id).
					Uint64("workout_item_id", existingItem.Id).
					Msg("failed to delete workout item in transaction")
				return nil, &domain.InternalServerError{Message: "Failed to update workout"}
			}
		}

		updatedItems := make([]domain.WorkoutItemResponse, 0, len(*workoutUpdate.Items))
		for i, item := range *workoutUpdate.Items {
			createdItem, createErr := s.createWorkoutItemInTx(ctx, actorUserId, id, i, &item, txWorkoutItemRepo, txSetRepo)
			if createErr != nil {
				return nil, createErr
			}
			updatedItems = append(updatedItems, *createdItem)
		}

		if err := tx.Commit(ctx); err != nil {
			s.logger.Error().
				Err(err).
				Str("operation", "commit_update_tx").
				Msg("failed to commit workout update transaction")
			return nil, &domain.InternalServerError{Message: "Failed to update workout"}
		}
		committed = true

		response := toWorkoutResponse(workout)
		response.Items = updatedItems
		return response, nil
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
	items, err := s.buildWorkoutItemResponses(ctx, actorUserId, workout.Id)
	if err != nil {
		return nil, err
	}
	response.Items = items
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
		IsPublic:  workout.IsPublic,
		CreatedAt: workout.CreatedAt,
		UpdatedAt: workout.UpdatedAt,
		DeletedAt: workout.DeletedAt,
	}
}

func (s *workoutService) createWorkoutItemInTx(
	ctx context.Context,
	actorUserId uint64,
	workoutId uint64,
	itemIndex int,
	item *domain.WorkoutItemCreateNested,
	workoutItemRepo domain.WorkoutItemRepository,
	setRepo domain.SetRepository,
) (*domain.WorkoutItemResponse, error) {
	if item.Exercise1Id == 0 {
		return nil, &domain.ValidationError{
			Field:   fmt.Sprintf("items[%d].exercise1Id", itemIndex),
			Message: "Exercise1Id is required",
		}
	}
	if item.OrderIndex == 0 {
		return nil, &domain.ValidationError{
			Field:   fmt.Sprintf("items[%d].orderIndex", itemIndex),
			Message: "OrderIndex must be greater than 0",
		}
	}
	if item.Exercise3Id != nil && item.Exercise2Id == nil {
		return nil, &domain.ValidationError{
			Field:   fmt.Sprintf("items[%d].exercise3Id", itemIndex),
			Message: "Exercise2Id is required when Exercise3Id is set",
		}
	}

	setId, err := s.findOrCreateSetInTx(ctx, item.Set.Type, item.Set.SetInformation, setRepo)
	if err != nil {
		return nil, err
	}

	workoutItem := domain.WorkoutItem{
		WorkoutId:   workoutId,
		Exercise1Id: uint64(item.Exercise1Id),
		Exercise2Id: toUint64Ptr(item.Exercise2Id),
		Exercise3Id: toUint64Ptr(item.Exercise3Id),
		OrderIndex:  item.OrderIndex,
		SetsId:      setId,
	}

	if err := workoutItemRepo.Create(ctx, actorUserId, &workoutItem); err != nil {
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
		}
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.ValidationError{
				Field:   fmt.Sprintf("items[%d]", itemIndex),
				Message: "Exercise or set references are invalid",
			}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "create_workout_item_tx").
			Uint64("workout_id", workoutId).
			Int("item_index", itemIndex).
			Msg("failed to create workout item in transaction")
		return nil, &domain.InternalServerError{Message: "Failed to create workout"}
	}

	createdSet, err := setRepo.GetById(ctx, setId)
	if err != nil {
		s.logger.Error().
			Err(err).
			Str("operation", "get_set_by_id_after_create_workout_item").
			Uint64("set_id", setId).
			Msg("failed to load set for workout item response")
		return nil, &domain.InternalServerError{Message: "Failed to create workout"}
	}

	response := toWorkoutItemResponse(&workoutItem)
	response.Set = toSetResponse(createdSet)
	return response, nil
}

func (s *workoutService) findOrCreateSetInTx(
	ctx context.Context,
	setType domain.SetType,
	setInformation []byte,
	setRepo domain.SetRepository,
) (uint64, error) {
	normalized, err := domain.NormalizeSetInformation(setType, setInformation)
	if err != nil {
		return 0, &domain.ValidationError{Field: "items[].set.setInformation", Message: err.Error()}
	}

	hash, err := domain.HashSetConfiguration(setType, normalized)
	if err != nil {
		s.logger.Error().Err(err).Str("operation", "hash_set_configuration").Msg("failed to hash set configuration")
		return 0, &domain.InternalServerError{Message: "Failed to create workout"}
	}

	info, err := setRepo.GetSetInformationByHash(ctx, hash)
	if err != nil {
		if !errors.Is(err, repository.ErrNotFound) {
			s.logger.Error().Err(err).Str("operation", "get_set_information_by_hash").Msg("failed to lookup set information")
			return 0, &domain.InternalServerError{Message: "Failed to create workout"}
		}

		info = &domain.SetInformationRecord{
			Type:           setType,
			SetInformation: normalized,
			Hash:           hash,
		}

		if err := setRepo.CreateSetInformation(ctx, info); err != nil {
			if errors.Is(err, repository.ErrConflict) {
				conflictingInfo, conflictErr := setRepo.GetSetInformationByHash(ctx, hash)
				if conflictErr == nil {
					info = conflictingInfo
				} else {
					s.logger.Error().
						Err(conflictErr).
						Str("operation", "get_set_information_by_hash_after_conflict").
						Msg("failed to resolve set information dedupe conflict")
					return 0, &domain.InternalServerError{Message: "Failed to create workout"}
				}
			} else {
				s.logger.Error().Err(err).Str("operation", "create_set_information").Msg("failed to create set information")
				return 0, &domain.InternalServerError{Message: "Failed to create workout"}
			}
		}
	}

	set := domain.Set{SetInformationId: info.Id}
	if err := setRepo.Create(ctx, &set); err != nil {
		s.logger.Error().Err(err).Str("operation", "create_set").Msg("failed to create set row")
		return 0, &domain.InternalServerError{Message: "Failed to create workout"}
	}

	return set.Id, nil
}

func (s *workoutService) buildWorkoutItemResponses(
	ctx context.Context,
	actorUserId uint64,
	workoutId uint64,
) ([]domain.WorkoutItemResponse, error) {
	if s.workoutItemRepo == nil || s.setRepo == nil {
		return []domain.WorkoutItemResponse{}, nil
	}

	workoutItems, err := s.workoutItemRepo.ListByWorkoutId(ctx, actorUserId, workoutId, nil, nil)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: workoutId}
		}
		if errors.Is(err, repository.ErrForbidden) {
			return nil, &domain.ForbiddenError{Message: "You do not own this workout"}
		}
		s.logger.Error().
			Err(err).
			Str("operation", "list_workout_items").
			Uint64("workout_id", workoutId).
			Msg("failed to list workout items for workout response")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve workout"}
	}

	responseItems := make([]domain.WorkoutItemResponse, 0, len(workoutItems))
	for _, workoutItem := range workoutItems {
		itemResponse := toWorkoutItemResponse(workoutItem)

		set, err := s.setRepo.GetById(ctx, workoutItem.SetsId)
		if err != nil {
			s.logger.Error().
				Err(err).
				Str("operation", "get_set_by_id_for_workout_response").
				Uint64("set_id", workoutItem.SetsId).
				Uint64("workout_id", workoutId).
				Msg("failed to load set while building workout response")
			return nil, &domain.InternalServerError{Message: "Failed to retrieve workout"}
		}
		itemResponse.Set = toSetResponse(set)

		responseItems = append(responseItems, *itemResponse)
	}

	return responseItems, nil
}
