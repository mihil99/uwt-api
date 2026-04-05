package postgres_test

import (
	"context"
	"testing"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func statusPtr(status domain.TrackingStatus) *domain.TrackingStatus {
	return &status
}

func createTrackedWorkoutUserAndWorkout(t *testing.T, ctx context.Context, userRepo domain.UserRepository, workoutRepo domain.WorkoutRepository, title string) (uint64, uint64) {
	t.Helper()

	user := domain.User{}
	require.NoError(t, userRepo.Create(ctx, &user))

	workout := domain.Workout{
		UserId: user.Id,
		Title:  title,
	}
	require.NoError(t, workoutRepo.Create(ctx, &workout))

	return user.Id, workout.Id
}

func TestTrackedWorkoutRepository_Create(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewTrackedWorkoutRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)
	workoutRepo := postgres.NewWorkoutRepository(testDbPool)

	t.Run("Creates tracked workout from template", func(t *testing.T) {
		cleanTables(t)
		userId, workoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "Template")

		tracked := domain.TrackedWorkout{
			WorkoutId: helpers.Uint64Ptr(workoutId),
			UserId:    userId,
			Status:    domain.TrackingStatusPlanned,
		}
		require.NoError(t, r.Create(ctx, &tracked))
		assert.NotZero(t, tracked.Id)
		require.NotNil(t, tracked.WorkoutId)
		assert.Equal(t, workoutId, *tracked.WorkoutId)
		assert.Equal(t, domain.TrackingStatusPlanned, tracked.Status)
	})

	t.Run("Creates freestyle tracked workout with null workout_id", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		require.NoError(t, userRepo.Create(ctx, &user))

		tracked := domain.TrackedWorkout{
			WorkoutId: nil,
			UserId:    user.Id,
			Status:    domain.TrackingStatusCurrent,
		}
		require.NoError(t, r.Create(ctx, &tracked))
		assert.NotZero(t, tracked.Id)
		assert.Nil(t, tracked.WorkoutId)
		assert.Equal(t, domain.TrackingStatusCurrent, tracked.Status)
	})

	t.Run("Returns forbidden when template workout belongs to another user", func(t *testing.T) {
		cleanTables(t)
		ownerUserId, workoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "Owner Template")
		_ = ownerUserId

		otherUser := domain.User{}
		require.NoError(t, userRepo.Create(ctx, &otherUser))

		tracked := domain.TrackedWorkout{
			WorkoutId: helpers.Uint64Ptr(workoutId),
			UserId:    otherUser.Id,
			Status:    domain.TrackingStatusPlanned,
		}
		err := r.Create(ctx, &tracked)
		assert.ErrorIs(t, err, repository.ErrForbidden)
	})

	t.Run("Returns not found for non-existent template workout", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		require.NoError(t, userRepo.Create(ctx, &user))

		tracked := domain.TrackedWorkout{
			WorkoutId: helpers.Uint64Ptr(999999),
			UserId:    user.Id,
			Status:    domain.TrackingStatusPlanned,
		}
		err := r.Create(ctx, &tracked)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})
}

func TestTrackedWorkoutRepository_GetById(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewTrackedWorkoutRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)
	workoutRepo := postgres.NewWorkoutRepository(testDbPool)

	t.Run("Returns tracked workout if valid id", func(t *testing.T) {
		cleanTables(t)
		userId, workoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "Template")

		tracked := domain.TrackedWorkout{
			WorkoutId: helpers.Uint64Ptr(workoutId),
			UserId:    userId,
			Status:    domain.TrackingStatusPlanned,
		}
		require.NoError(t, r.Create(ctx, &tracked))

		found, err := r.GetById(ctx, tracked.Id)
		require.NoError(t, err)
		assert.EqualValues(t, tracked.Id, found.Id)
		require.NotNil(t, found.WorkoutId)
		assert.Equal(t, workoutId, *found.WorkoutId)
	})

	t.Run("Returns not found when tracked workout does not exist", func(t *testing.T) {
		cleanTables(t)
		found, err := r.GetById(ctx, 999999)
		assert.Nil(t, found)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})
}

func TestTrackedWorkoutRepository_List(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewTrackedWorkoutRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)
	workoutRepo := postgres.NewWorkoutRepository(testDbPool)

	t.Run("Lists tracked workouts by user and status filter", func(t *testing.T) {
		cleanTables(t)
		user1Id, user1WorkoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "User1 Template")
		user2Id, user2WorkoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "User2 Template")

		tracked1 := domain.TrackedWorkout{WorkoutId: helpers.Uint64Ptr(user1WorkoutId), UserId: user1Id, Status: domain.TrackingStatusPlanned}
		tracked2 := domain.TrackedWorkout{WorkoutId: nil, UserId: user1Id, Status: domain.TrackingStatusCurrent}
		tracked3 := domain.TrackedWorkout{WorkoutId: helpers.Uint64Ptr(user2WorkoutId), UserId: user2Id, Status: domain.TrackingStatusPlanned}
		require.NoError(t, r.Create(ctx, &tracked1))
		require.NoError(t, r.Create(ctx, &tracked2))
		require.NoError(t, r.Create(ctx, &tracked3))

		allUser1, err := r.List(ctx, user1Id, nil, nil, nil)
		require.NoError(t, err)
		require.Len(t, allUser1, 2)
		assert.Equal(t, tracked1.Id, allUser1[0].Id)
		assert.Equal(t, tracked2.Id, allUser1[1].Id)

		plannedUser1, err := r.List(ctx, user1Id, statusPtr(domain.TrackingStatusPlanned), nil, nil)
		require.NoError(t, err)
		require.Len(t, plannedUser1, 1)
		assert.Equal(t, tracked1.Id, plannedUser1[0].Id)
	})
}

func TestTrackedWorkoutRepository_Update(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewTrackedWorkoutRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)
	workoutRepo := postgres.NewWorkoutRepository(testDbPool)

	t.Run("Supports status transitions planned current done", func(t *testing.T) {
		cleanTables(t)
		userId, workoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "Template")

		tracked := domain.TrackedWorkout{
			WorkoutId: helpers.Uint64Ptr(workoutId),
			UserId:    userId,
			Status:    domain.TrackingStatusPlanned,
		}
		require.NoError(t, r.Create(ctx, &tracked))

		currentPatch := domain.TrackedWorkoutPatch{Status: statusPtr(domain.TrackingStatusCurrent)}
		current, err := r.Update(ctx, tracked.Id, userId, &currentPatch)
		require.NoError(t, err)
		assert.Equal(t, domain.TrackingStatusCurrent, current.Status)

		donePatch := domain.TrackedWorkoutPatch{Status: statusPtr(domain.TrackingStatusDone)}
		done, err := r.Update(ctx, tracked.Id, userId, &donePatch)
		require.NoError(t, err)
		assert.Equal(t, domain.TrackingStatusDone, done.Status)
	})

	t.Run("Returns forbidden when updating another user's tracked workout", func(t *testing.T) {
		cleanTables(t)
		ownerUserId, workoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "Owner Template")
		otherUser := domain.User{}
		require.NoError(t, userRepo.Create(ctx, &otherUser))

		tracked := domain.TrackedWorkout{
			WorkoutId: helpers.Uint64Ptr(workoutId),
			UserId:    ownerUserId,
			Status:    domain.TrackingStatusPlanned,
		}
		require.NoError(t, r.Create(ctx, &tracked))

		patch := domain.TrackedWorkoutPatch{Status: statusPtr(domain.TrackingStatusDone)}
		updated, err := r.Update(ctx, tracked.Id, otherUser.Id, &patch)
		assert.Nil(t, updated)
		assert.ErrorIs(t, err, repository.ErrForbidden)
	})
}

func TestTrackedWorkoutRepository_Delete(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewTrackedWorkoutRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)
	workoutRepo := postgres.NewWorkoutRepository(testDbPool)

	t.Run("Deletes tracked workout successfully", func(t *testing.T) {
		cleanTables(t)
		userId, workoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "Template")

		tracked := domain.TrackedWorkout{
			WorkoutId: helpers.Uint64Ptr(workoutId),
			UserId:    userId,
			Status:    domain.TrackingStatusPlanned,
		}
		require.NoError(t, r.Create(ctx, &tracked))

		require.NoError(t, r.Delete(ctx, tracked.Id, userId))
		_, err := r.GetById(ctx, tracked.Id)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Returns forbidden when deleting another user's tracked workout", func(t *testing.T) {
		cleanTables(t)
		ownerUserId, workoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "Owner Template")
		otherUser := domain.User{}
		require.NoError(t, userRepo.Create(ctx, &otherUser))

		tracked := domain.TrackedWorkout{
			WorkoutId: helpers.Uint64Ptr(workoutId),
			UserId:    ownerUserId,
			Status:    domain.TrackingStatusPlanned,
		}
		require.NoError(t, r.Create(ctx, &tracked))

		err := r.Delete(ctx, tracked.Id, otherUser.Id)
		assert.ErrorIs(t, err, repository.ErrForbidden)
	})
}

func TestTrackedWorkoutRepository_WithTx(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewTrackedWorkoutRepository(testDbPool)
	userRepo := postgres.NewUserRepository(testDbPool)
	workoutRepo := postgres.NewWorkoutRepository(testDbPool)

	t.Run("Rolls back writes when transaction is rolled back", func(t *testing.T) {
		cleanTables(t)
		userId, workoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "Template")

		tx, err := testDbPool.Begin(ctx)
		require.NoError(t, err)
		txRepo := r.WithTx(tx)

		tracked := domain.TrackedWorkout{
			WorkoutId: helpers.Uint64Ptr(workoutId),
			UserId:    userId,
			Status:    domain.TrackingStatusPlanned,
		}
		require.NoError(t, txRepo.Create(ctx, &tracked))
		trackedId := tracked.Id

		require.NoError(t, tx.Rollback(ctx))

		_, err = r.GetById(ctx, trackedId)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Persists writes when transaction is committed", func(t *testing.T) {
		cleanTables(t)
		userId, workoutId := createTrackedWorkoutUserAndWorkout(t, ctx, userRepo, workoutRepo, "Template")

		tx, err := testDbPool.Begin(ctx)
		require.NoError(t, err)
		txRepo := r.WithTx(tx)

		tracked := domain.TrackedWorkout{
			WorkoutId: helpers.Uint64Ptr(workoutId),
			UserId:    userId,
			Status:    domain.TrackingStatusPlanned,
		}
		require.NoError(t, txRepo.Create(ctx, &tracked))
		trackedId := tracked.Id

		require.NoError(t, tx.Commit(ctx))

		found, err := r.GetById(ctx, trackedId)
		require.NoError(t, err)
		assert.Equal(t, trackedId, found.Id)
	})
}
