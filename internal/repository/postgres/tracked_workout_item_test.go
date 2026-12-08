package postgres_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type trackedWorkoutItemDeps struct {
	OwnerUserId      uint64
	TrackedWorkoutId uint64
	WorkoutItemId    uint64
}

func seedTrackedWorkoutItemDeps(t *testing.T) trackedWorkoutItemDeps {
	t.Helper()
	ctx := context.Background()
	deps := seedWorkoutItemDeps(t)

	workoutItemRepo := postgres.NewWorkoutItemRepository(testDbPool)
	trackedWorkoutRepo := postgres.NewTrackedWorkoutRepository(testDbPool)

	workoutItem := domain.WorkoutItem{
		WorkoutId:   deps.WorkoutId,
		Exercise1Id: deps.Exercise1Id,
		OrderIndex:  1,
		SetsId:      deps.SetId,
	}
	require.NoError(t, workoutItemRepo.Create(ctx, deps.OwnerUserId, &workoutItem))

	trackedWorkout := domain.TrackedWorkout{
		WorkoutId: helpers.Uint64Ptr(deps.WorkoutId),
		UserId:    deps.OwnerUserId,
		Status:    domain.TrackingStatusCurrent,
	}
	require.NoError(t, trackedWorkoutRepo.Create(ctx, &trackedWorkout))

	return trackedWorkoutItemDeps{
		OwnerUserId:      deps.OwnerUserId,
		TrackedWorkoutId: trackedWorkout.Id,
		WorkoutItemId:    workoutItem.Id,
	}
}

func TestTrackedWorkoutItemRepository_CreateGetListUpdateDelete(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewTrackedWorkoutItemRepository(testDbPool)

	t.Run("Creates lists updates and deletes tracked workout item", func(t *testing.T) {
		cleanTables(t)
		deps := seedTrackedWorkoutItemDeps(t)

		item := domain.TrackedWorkoutItem{
			TrackedWorkoutId:    deps.TrackedWorkoutId,
			WorkoutItemId:       deps.WorkoutItemId,
			Status:              domain.TrackingStatusPlanned,
			AsPlanned:           true,
			TrackingInformation: json.RawMessage(`{"planned":{"sets":[{"reps":8}]},"actual":null}`),
		}
		require.NoError(t, r.Create(ctx, &item))
		assert.NotZero(t, item.Id)

		found, err := r.GetById(ctx, item.Id)
		require.NoError(t, err)
		assert.Equal(t, item.TrackedWorkoutId, found.TrackedWorkoutId)
		assert.True(t, found.AsPlanned)
		assert.JSONEq(t, string(item.TrackingInformation), string(found.TrackingInformation))

		listed, err := r.ListByTrackedWorkoutId(ctx, deps.TrackedWorkoutId, nil, nil)
		require.NoError(t, err)
		require.Len(t, listed, 1)
		assert.Equal(t, item.Id, listed[0].Id)

		nextStatus := domain.TrackingStatusDone
		nextAsPlanned := false
		nextInfo := json.RawMessage(`{"planned":{"sets":[{"reps":8}]},"actual":{"sets":[{"reps":8}]}}`)
		updated, err := r.Update(ctx, item.Id, &domain.TrackedWorkoutItemPatch{
			Status:              &nextStatus,
			AsPlanned:           &nextAsPlanned,
			TrackingInformation: &nextInfo,
		})
		require.NoError(t, err)
		assert.Equal(t, domain.TrackingStatusDone, updated.Status)
		assert.False(t, updated.AsPlanned)
		assert.JSONEq(t, string(nextInfo), string(updated.TrackingInformation))

		require.NoError(t, r.Delete(ctx, item.Id))
		_, err = r.GetById(ctx, item.Id)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Returns not found for missing foreign key references", func(t *testing.T) {
		cleanTables(t)
		item := domain.TrackedWorkoutItem{
			TrackedWorkoutId:    999999,
			WorkoutItemId:       999999,
			Status:              domain.TrackingStatusPlanned,
			TrackingInformation: json.RawMessage(`{"planned":null,"actual":null}`),
		}
		err := r.Create(ctx, &item)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})
}

func TestTrackedWorkoutItemRepository_WithTx(t *testing.T) {
	ctx := context.Background()
	baseRepo := postgres.NewTrackedWorkoutItemRepository(testDbPool)

	t.Run("Rolls back writes when transaction is rolled back", func(t *testing.T) {
		cleanTables(t)
		deps := seedTrackedWorkoutItemDeps(t)

		tx, err := testDbPool.Begin(ctx)
		require.NoError(t, err)
		txRepo := baseRepo.WithTx(tx)

		item := domain.TrackedWorkoutItem{
			TrackedWorkoutId:    deps.TrackedWorkoutId,
			WorkoutItemId:       deps.WorkoutItemId,
			Status:              domain.TrackingStatusPlanned,
			TrackingInformation: json.RawMessage(`{"planned":null,"actual":null}`),
		}
		require.NoError(t, txRepo.Create(ctx, &item))
		itemId := item.Id

		require.NoError(t, tx.Rollback(ctx))

		_, err = baseRepo.GetById(ctx, itemId)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Persists writes when transaction is committed", func(t *testing.T) {
		cleanTables(t)
		deps := seedTrackedWorkoutItemDeps(t)

		tx, err := testDbPool.Begin(ctx)
		require.NoError(t, err)
		txRepo := baseRepo.WithTx(tx)

		item := domain.TrackedWorkoutItem{
			TrackedWorkoutId:    deps.TrackedWorkoutId,
			WorkoutItemId:       deps.WorkoutItemId,
			Status:              domain.TrackingStatusPlanned,
			TrackingInformation: json.RawMessage(`{"planned":null,"actual":null}`),
		}
		require.NoError(t, txRepo.Create(ctx, &item))
		itemId := item.Id

		require.NoError(t, tx.Commit(ctx))

		found, err := baseRepo.GetById(ctx, itemId)
		require.NoError(t, err)
		assert.Equal(t, itemId, found.Id)
	})
}
