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

type workoutItemDeps struct {
	OwnerUserId uint64
	OtherUserId uint64
	WorkoutId   uint64
	Exercise1Id uint64
	Exercise2Id uint64
	Exercise3Id uint64
	SetId       uint64
}

func seedWorkoutItemDeps(t *testing.T) workoutItemDeps {
	t.Helper()
	ctx := context.Background()

	userRepo := postgres.NewUserRepository(testDbPool)
	workoutRepo := postgres.NewWorkoutRepository(testDbPool)
	exerciseRepo := postgres.NewExerciseRepository(testDbPool)
	setRepo := postgres.NewSetRepository(testDbPool)

	owner := domain.User{}
	require.NoError(t, userRepo.Create(ctx, &owner))
	other := domain.User{}
	require.NoError(t, userRepo.Create(ctx, &other))

	workout := domain.Workout{
		UserId: owner.Id,
		Title:  "Push Day",
	}
	require.NoError(t, workoutRepo.Create(ctx, &workout))

	makeExercise := func(title string) uint64 {
		exercise := domain.Exercise{
			UserId:       helpers.Uint64Ptr(owner.Id),
			Title:        title,
			BodyPart:     domain.BodyPartChest,
			ExerciseType: domain.ExerciseTypeStrength,
			Equipment:    domain.EquipmentBarbell,
			IsPublic:     false,
		}
		require.NoError(t, exerciseRepo.Create(ctx, &exercise))
		return exercise.Id
	}

	exercise1Id := makeExercise("Bench Press")
	exercise2Id := makeExercise("Incline Press")
	exercise3Id := makeExercise("Cable Fly")

	payload := json.RawMessage(`{"sets":[{"reps":8,"weight":80}]}`)
	info := createSetInformationRecord(t, setRepo, ctx, domain.SetTypeStraight, payload)
	set := domain.Set{SetInformationId: info.Id}
	require.NoError(t, setRepo.Create(ctx, &set))

	return workoutItemDeps{
		OwnerUserId: owner.Id,
		OtherUserId: other.Id,
		WorkoutId:   workout.Id,
		Exercise1Id: exercise1Id,
		Exercise2Id: exercise2Id,
		Exercise3Id: exercise3Id,
		SetId:       set.Id,
	}
}

func TestWorkoutItemRepository_Create(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewWorkoutItemRepository(testDbPool)

	t.Run("Creates single-exercise workout item", func(t *testing.T) {
		cleanTables(t)
		deps := seedWorkoutItemDeps(t)

		item := domain.WorkoutItem{
			WorkoutId:   deps.WorkoutId,
			Exercise1Id: deps.Exercise1Id,
			OrderIndex:  1,
			SetsId:      deps.SetId,
		}
		require.NoError(t, r.Create(ctx, deps.OwnerUserId, &item))
		assert.NotZero(t, item.Id)
		assert.Nil(t, item.Exercise2Id)
		assert.Nil(t, item.Exercise3Id)
	})

	t.Run("Creates superset workout item with 3 exercises", func(t *testing.T) {
		cleanTables(t)
		deps := seedWorkoutItemDeps(t)

		item := domain.WorkoutItem{
			WorkoutId:   deps.WorkoutId,
			Exercise1Id: deps.Exercise1Id,
			Exercise2Id: helpers.Uint64Ptr(deps.Exercise2Id),
			Exercise3Id: helpers.Uint64Ptr(deps.Exercise3Id),
			OrderIndex:  2,
			SetsId:      deps.SetId,
		}
		require.NoError(t, r.Create(ctx, deps.OwnerUserId, &item))
		require.NotNil(t, item.Exercise2Id)
		require.NotNil(t, item.Exercise3Id)
		assert.Equal(t, deps.Exercise2Id, *item.Exercise2Id)
		assert.Equal(t, deps.Exercise3Id, *item.Exercise3Id)
	})

	t.Run("Returns forbidden when workout belongs to another user", func(t *testing.T) {
		cleanTables(t)
		deps := seedWorkoutItemDeps(t)

		item := domain.WorkoutItem{
			WorkoutId:   deps.WorkoutId,
			Exercise1Id: deps.Exercise1Id,
			OrderIndex:  1,
			SetsId:      deps.SetId,
		}
		err := r.Create(ctx, deps.OtherUserId, &item)
		assert.ErrorIs(t, err, repository.ErrForbidden)
	})

	t.Run("Returns not found when referenced entities are missing", func(t *testing.T) {
		cleanTables(t)
		deps := seedWorkoutItemDeps(t)

		item := domain.WorkoutItem{
			WorkoutId:   deps.WorkoutId,
			Exercise1Id: 999999,
			OrderIndex:  1,
			SetsId:      deps.SetId,
		}
		err := r.Create(ctx, deps.OwnerUserId, &item)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})
}

func TestWorkoutItemRepository_GetListUpdateDelete(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewWorkoutItemRepository(testDbPool)

	t.Run("Gets lists updates and deletes owned workout items", func(t *testing.T) {
		cleanTables(t)
		deps := seedWorkoutItemDeps(t)

		first := domain.WorkoutItem{
			WorkoutId:   deps.WorkoutId,
			Exercise1Id: deps.Exercise1Id,
			OrderIndex:  1,
			SetsId:      deps.SetId,
		}
		second := domain.WorkoutItem{
			WorkoutId:   deps.WorkoutId,
			Exercise1Id: deps.Exercise2Id,
			OrderIndex:  2,
			SetsId:      deps.SetId,
		}
		require.NoError(t, r.Create(ctx, deps.OwnerUserId, &first))
		require.NoError(t, r.Create(ctx, deps.OwnerUserId, &second))

		found, err := r.GetById(ctx, deps.OwnerUserId, first.Id)
		require.NoError(t, err)
		assert.Equal(t, first.Id, found.Id)

		list, err := r.ListByWorkoutId(ctx, deps.OwnerUserId, deps.WorkoutId, helpers.UintPtr(10), helpers.UintPtr(0))
		require.NoError(t, err)
		require.Len(t, list, 2)
		assert.Equal(t, first.Id, list[0].Id)
		assert.Equal(t, second.Id, list[1].Id)

		patch := domain.WorkoutItemPatch{
			Exercise2Id: helpers.Uint64Ptr(deps.Exercise2Id),
			OrderIndex:  helpers.Uint8Ptr(3),
		}
		updated, err := r.Update(ctx, deps.OwnerUserId, first.Id, &patch)
		require.NoError(t, err)
		require.NotNil(t, updated.Exercise2Id)
		assert.Equal(t, deps.Exercise2Id, *updated.Exercise2Id)
		assert.Equal(t, uint8(3), updated.OrderIndex)

		require.NoError(t, r.Delete(ctx, deps.OwnerUserId, first.Id))
		_, err = r.GetById(ctx, deps.OwnerUserId, first.Id)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Returns ownership errors", func(t *testing.T) {
		cleanTables(t)
		deps := seedWorkoutItemDeps(t)

		item := domain.WorkoutItem{
			WorkoutId:   deps.WorkoutId,
			Exercise1Id: deps.Exercise1Id,
			OrderIndex:  1,
			SetsId:      deps.SetId,
		}
		require.NoError(t, r.Create(ctx, deps.OwnerUserId, &item))

		_, err := r.GetById(ctx, deps.OtherUserId, item.Id)
		assert.ErrorIs(t, err, repository.ErrForbidden)

		_, err = r.Update(ctx, deps.OtherUserId, item.Id, &domain.WorkoutItemPatch{OrderIndex: helpers.Uint8Ptr(9)})
		assert.ErrorIs(t, err, repository.ErrForbidden)

		err = r.Delete(ctx, deps.OtherUserId, item.Id)
		assert.ErrorIs(t, err, repository.ErrForbidden)

		_, err = r.ListByWorkoutId(ctx, deps.OtherUserId, deps.WorkoutId, nil, nil)
		assert.ErrorIs(t, err, repository.ErrForbidden)
	})
}

func TestWorkoutItemRepository_WithTx(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewWorkoutItemRepository(testDbPool)

	t.Run("Rolls back writes when transaction is rolled back", func(t *testing.T) {
		cleanTables(t)
		deps := seedWorkoutItemDeps(t)

		tx, err := testDbPool.Begin(ctx)
		require.NoError(t, err)
		txRepo := r.WithTx(tx)

		item := domain.WorkoutItem{
			WorkoutId:   deps.WorkoutId,
			Exercise1Id: deps.Exercise1Id,
			OrderIndex:  1,
			SetsId:      deps.SetId,
		}
		require.NoError(t, txRepo.Create(ctx, deps.OwnerUserId, &item))
		itemId := item.Id

		require.NoError(t, tx.Rollback(ctx))

		_, err = r.GetById(ctx, deps.OwnerUserId, itemId)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Persists writes when transaction is committed", func(t *testing.T) {
		cleanTables(t)
		deps := seedWorkoutItemDeps(t)

		tx, err := testDbPool.Begin(ctx)
		require.NoError(t, err)
		txRepo := r.WithTx(tx)

		item := domain.WorkoutItem{
			WorkoutId:   deps.WorkoutId,
			Exercise1Id: deps.Exercise1Id,
			OrderIndex:  1,
			SetsId:      deps.SetId,
		}
		require.NoError(t, txRepo.Create(ctx, deps.OwnerUserId, &item))
		itemId := item.Id

		require.NoError(t, tx.Commit(ctx))

		found, err := r.GetById(ctx, deps.OwnerUserId, itemId)
		require.NoError(t, err)
		assert.Equal(t, itemId, found.Id)
	})
}
