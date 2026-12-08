package service_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/platform/logging"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/mihil99/uwt-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func trackingStatusPtr(status domain.TrackingStatus) *domain.TrackingStatus {
	return &status
}

func TestTrackedWorkoutService_CreateFromTemplateCopiesItems(t *testing.T) {
	pool := atomicTestPool(t)
	logger := logging.NewDiscard()

	trackedWorkoutRepo := postgres.NewTrackedWorkoutRepository(pool)
	trackedWorkoutItemRepo := postgres.NewTrackedWorkoutItemRepository(pool)
	workoutRepo := postgres.NewWorkoutRepository(pool)
	workoutItemRepo := postgres.NewWorkoutItemRepository(pool)
	setRepo := postgres.NewSetRepository(pool)
	userRepo := postgres.NewUserRepository(pool)
	exerciseRepo := postgres.NewExerciseRepository(pool)

	svc := service.NewTrackedWorkoutService(pool, trackedWorkoutRepo, workoutItemRepo, trackedWorkoutItemRepo, logger)

	cleanAtomicTables(t, pool)
	userId := createAtomicUser(t, userRepo)

	exercise1Id := createAtomicExercise(t, exerciseRepo, userId, "Bench Press")
	exercise2Id := createAtomicExercise(t, exerciseRepo, userId, "Incline Bench Press")

	workout := domain.Workout{
		UserId: userId,
		Title:  "Push Template",
	}
	require.NoError(t, workoutRepo.Create(context.Background(), &workout))

	setInformation := json.RawMessage(`{"sets":[{"reps":10,"weight":20}]}`)
	hash, err := domain.HashSetConfiguration(domain.SetTypeStraight, setInformation)
	require.NoError(t, err)

	setInformationRecord := domain.SetInformationRecord{
		Type:           domain.SetTypeStraight,
		SetInformation: setInformation,
		Hash:           hash,
	}
	require.NoError(t, setRepo.CreateSetInformation(context.Background(), &setInformationRecord))

	set := domain.Set{SetInformationId: setInformationRecord.Id}
	require.NoError(t, setRepo.Create(context.Background(), &set))

	itemOne := domain.WorkoutItem{
		WorkoutId:   workout.Id,
		Exercise1Id: exercise1Id,
		OrderIndex:  1,
		SetsId:      set.Id,
	}
	require.NoError(t, workoutItemRepo.Create(context.Background(), userId, &itemOne))

	itemTwo := domain.WorkoutItem{
		WorkoutId:   workout.Id,
		Exercise1Id: exercise2Id,
		OrderIndex:  2,
		SetsId:      set.Id,
	}
	require.NoError(t, workoutItemRepo.Create(context.Background(), userId, &itemTwo))

	ctx := domain.ContextWithUserID(context.Background(), userId)
	response, err := svc.Create(ctx, &domain.TrackedWorkoutCreate{
		WorkoutId: helpers.DomainIdPtr(&workout.Id),
	})
	require.NoError(t, err)
	require.NotNil(t, response)
	require.NotNil(t, response.WorkoutId)
	assert.Equal(t, domain.Id(workout.Id), *response.WorkoutId)
	assert.Equal(t, domain.TrackingStatusCurrent, response.Status)
	assert.True(t, response.AsPlanned)

	var trackedItemCount int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM tracked_workout_items WHERE tracked_workout_id = $1 AND deleted_at IS NULL`, uint64(response.Id)).Scan(&trackedItemCount))
	assert.Equal(t, 2, trackedItemCount)

	var plannedItemCount int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM tracked_workout_items WHERE tracked_workout_id = $1 AND status = 'PLANNED'`, uint64(response.Id)).Scan(&plannedItemCount))
	assert.Equal(t, 2, plannedItemCount)

	var asPlannedItemCount int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM tracked_workout_items WHERE tracked_workout_id = $1 AND as_planned = true`, uint64(response.Id)).Scan(&asPlannedItemCount))
	assert.Equal(t, 2, asPlannedItemCount)
}

func TestTrackedWorkoutService_FreestyleUpdateListDeleteFlow(t *testing.T) {
	pool := atomicTestPool(t)
	logger := logging.NewDiscard()

	trackedWorkoutRepo := postgres.NewTrackedWorkoutRepository(pool)
	trackedWorkoutItemRepo := postgres.NewTrackedWorkoutItemRepository(pool)
	workoutItemRepo := postgres.NewWorkoutItemRepository(pool)
	userRepo := postgres.NewUserRepository(pool)

	svc := service.NewTrackedWorkoutService(pool, trackedWorkoutRepo, workoutItemRepo, trackedWorkoutItemRepo, logger)

	cleanAtomicTables(t, pool)
	userId := createAtomicUser(t, userRepo)
	ctx := domain.ContextWithUserID(context.Background(), userId)

	created, err := svc.Create(ctx, &domain.TrackedWorkoutCreate{})
	require.NoError(t, err)
	assert.Nil(t, created.WorkoutId)
	assert.Equal(t, domain.TrackingStatusCurrent, created.Status)
	assert.False(t, created.AsPlanned)

	updated, err := svc.Update(ctx, uint64(created.Id), &domain.TrackedWorkoutUpdate{
		Status: trackingStatusPtr(domain.TrackingStatusDone),
	})
	require.NoError(t, err)
	assert.Equal(t, domain.TrackingStatusDone, updated.Status)

	doneStatus := domain.TrackingStatusDone
	listed, err := svc.List(ctx, &doneStatus, nil, nil)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, created.Id, listed[0].Id)

	require.NoError(t, svc.Delete(ctx, uint64(created.Id)))
	_, err = svc.GetById(ctx, uint64(created.Id))
	require.Error(t, err)
}
