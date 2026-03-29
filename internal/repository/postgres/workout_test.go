package postgres_test

import (
	"context"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seedTestDbWorkout(t *testing.T, userId uint64) ([]domain.Workout, error) {
	ctx := context.Background()
	const insertCount = 100

	queryStr := `
		INSERT INTO workouts (user_id, title)
		VALUES (@user_id, @title)
		RETURNING *
	`

	batch := &pgx.Batch{}
	for i := range insertCount {
		batch.Queue(queryStr, pgx.NamedArgs{
			"user_id": userId,
			"title":   fmt.Sprintf("Workout %d", i),
		})
	}

	br := testDbPool.SendBatch(ctx, batch)

	insertedWorkouts := make([]domain.Workout, 0, insertCount)
	for range insertCount {
		rows, err := br.Query()
		if err != nil {
			t.Fatalf("Error while setting up db: %v\n", err)
		}
		insertedWorkout, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Workout])
		if err != nil {
			t.Fatalf("Error while setting up db: %v\n", err)
		}
		insertedWorkouts = append(insertedWorkouts, insertedWorkout)
	}

	if err := br.Close(); err != nil {
		return nil, err
	}
	return insertedWorkouts, nil
}

func TestWorkoutRepository_Create(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewWorkoutRepository(testDbPool)
	u := postgres.NewUserRepository(testDbPool)

	t.Run("Creates workout successfully", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before creating workout")

		workout := domain.Workout{
			UserId: user.Id,
			Title:  "Test workout",
		}
		err = r.Create(ctx, &workout)
		require.NoError(t, err, "Create operation should work")
		assert.NotNil(t, workout.Id, "Id should be filled in after creation")

		foundWorkout, err := r.GetById(ctx, workout.Id)
		require.NoError(t, err, "Need workout after creation")
		assert.EqualValues(t, workout, *foundWorkout)
	})

	t.Run("Returns error when user doesn't exist", func(t *testing.T) {
		cleanTables(t)
		workout := domain.Workout{
			UserId: 99999,
			Title:  "Invalid workout",
		}
		err := r.Create(ctx, &workout)
		assert.Error(t, err, "Create should fail for non-existent user")
	})

	t.Run("Populates timestamps automatically", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before creating workout")

		beforeCreationTime := time.Now()
		workout := domain.Workout{
			UserId: user.Id,
			Title:  "Timestamp workout",
		}
		err = r.Create(ctx, &workout)
		require.NoError(t, err, "Create operation should work")
		assert.NotNil(t, workout.CreatedAt, "CreatedAt should be filled after creation")
		assert.NotNil(t, workout.UpdatedAt, "UpdatedAt should be filled after creation")
		assert.Nil(t, workout.DeletedAt, "DeletedAt should be nil after creation")

		foundWorkout, err := r.GetById(ctx, workout.Id)
		require.NoError(t, err, "Need workout after creation")
		assert.NotNil(t, foundWorkout.CreatedAt, "CreatedAt should be filled in DB")
		assert.NotNil(t, foundWorkout.UpdatedAt, "UpdatedAt should be filled in DB")
		assert.Nil(t, foundWorkout.DeletedAt, "DeletedAt should be nil")
		assert.Less(t, beforeCreationTime, foundWorkout.CreatedAt)
		assert.Less(t, beforeCreationTime, foundWorkout.UpdatedAt)
		assert.Equal(t, foundWorkout.CreatedAt, foundWorkout.UpdatedAt)
	})
}

func TestWorkoutRepository_GetById(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewWorkoutRepository(testDbPool)
	u := postgres.NewUserRepository(testDbPool)

	t.Run("Returns workout if valid id", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before creating workout")

		workout := domain.Workout{
			UserId: user.Id,
			Title:  "Find me",
		}
		err = r.Create(ctx, &workout)
		require.NoError(t, err, "Need workout before lookup")

		foundWorkout, err := r.GetById(ctx, workout.Id)
		require.NoError(t, err, "GetById should work")
		assert.EqualValues(t, workout, *foundWorkout)
	})

	t.Run("Returns error if workout not found", func(t *testing.T) {
		cleanTables(t)
		workout, err := r.GetById(ctx, 99999)
		assert.Nil(t, workout, "Found workout should be nil")
		assert.Error(t, err, "Error should be returned when workout doesn't exist")
	})

	t.Run("Returns error when id is invalid", func(t *testing.T) {
		cleanTables(t)
		workout, err := r.GetById(ctx, 0)
		assert.Nil(t, workout, "Found workout should be nil")
		assert.Error(t, err, "Error should be returned when id is invalid")
	})
}

func TestWorkoutRepository_List(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewWorkoutRepository(testDbPool)
	u := postgres.NewUserRepository(testDbPool)

	t.Run("Returns all workouts from default case: 1 - 50", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before seeding workouts")
		_, err = seedTestDbWorkout(t, user.Id)
		require.NoError(t, err, "Error seeding workouts")

		workouts, err := r.List(ctx, nil, nil)
		require.NoError(t, err, "List should work")
		assert.Len(t, workouts, 50)
		for i, workout := range workouts {
			assert.Equal(t, fmt.Sprintf("Workout %d", i), workout.Title)
		}
	})

	t.Run("Returns workouts with right offset and limit", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before seeding workouts")
		_, err = seedTestDbWorkout(t, user.Id)
		require.NoError(t, err, "Error seeding workouts")

		workouts, err := r.List(ctx, helpers.UintPtr(20), helpers.UintPtr(10))
		require.NoError(t, err, "List should work")
		require.NotNil(t, workouts, "List should return workouts")
		assert.Len(t, workouts, 20)
		for i, workout := range workouts {
			assert.Equal(t, fmt.Sprintf("Workout %d", i+10), workout.Title)
		}
	})

	t.Run("Returns empty list if no workouts found", func(t *testing.T) {
		cleanTables(t)
		workouts, err := r.List(ctx, helpers.UintPtr(50), helpers.UintPtr(200000))
		require.NoError(t, err, "No results should still succeed")
		require.NotNil(t, workouts, "No results should return empty list")
		assert.Len(t, workouts, 0)
	})

	t.Run("Orders results consistently by id", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before seeding workouts")
		_, err = seedTestDbWorkout(t, user.Id)
		require.NoError(t, err, "Error seeding workouts")

		workouts, err := r.List(ctx, nil, nil)
		require.NoError(t, err, "List should work")
		require.NotNil(t, workouts, "List should return workouts")
		assert.Len(t, workouts, 50)
		assert.True(t, sort.SliceIsSorted(workouts, func(i, j int) bool {
			return workouts[i].Id < workouts[j].Id
		}))
	})
}

func TestWorkoutRepository_Update(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewWorkoutRepository(testDbPool)
	u := postgres.NewUserRepository(testDbPool)

	t.Run("Updates workout fields successfully", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before updating owned workout")

		workout := domain.Workout{
			UserId: user.Id,
			Title:  "Original title",
		}
		err = r.Create(ctx, &workout)
		require.NoError(t, err, "Need workout before update")

		workoutPatch := domain.WorkoutPatch{
			Title: helpers.StrPtr("Updated title"),
		}
		updatedWorkout, err := r.Update(ctx, workout.Id, user.Id, &workoutPatch)
		require.NoError(t, err, "Update should work")
		require.NotNil(t, updatedWorkout, "Updated workout should not be nil")
		assert.Equal(t, "Updated title", updatedWorkout.Title)

		foundWorkout, err := r.GetById(ctx, workout.Id)
		require.NoError(t, err, "Need workout after update")
		assert.EqualValues(t, updatedWorkout, foundWorkout)
	})

	t.Run("Keeps title unchanged when omitted", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before updating owned workout")

		workout := domain.Workout{
			UserId: user.Id,
			Title:  "Unchanged title",
		}
		err = r.Create(ctx, &workout)
		require.NoError(t, err, "Need workout before update")

		workoutPatch := domain.WorkoutPatch{}
		updatedWorkout, err := r.Update(ctx, workout.Id, user.Id, &workoutPatch)
		require.NoError(t, err, "Update should work")
		assert.Equal(t, "Unchanged title", updatedWorkout.Title)
	})

	t.Run("Returns not found when workout does not exist", func(t *testing.T) {
		cleanTables(t)
		workoutPatch := domain.WorkoutPatch{
			Title: helpers.StrPtr("Updated title"),
		}
		updatedWorkout, err := r.Update(ctx, 99999, 1, &workoutPatch)
		assert.Nil(t, updatedWorkout)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Returns forbidden when workout is owned by another user", func(t *testing.T) {
		cleanTables(t)
		owner := domain.User{}
		err := u.Create(ctx, &owner)
		require.NoError(t, err, "Need owner user")
		otherUser := domain.User{}
		err = u.Create(ctx, &otherUser)
		require.NoError(t, err, "Need non-owner user")

		workout := domain.Workout{
			UserId: owner.Id,
			Title:  "Owner workout",
		}
		err = r.Create(ctx, &workout)
		require.NoError(t, err, "Need workout before update")

		workoutPatch := domain.WorkoutPatch{
			Title: helpers.StrPtr("Hacked title"),
		}
		updatedWorkout, err := r.Update(ctx, workout.Id, otherUser.Id, &workoutPatch)
		assert.Nil(t, updatedWorkout)
		assert.ErrorIs(t, err, repository.ErrForbidden)
	})
}

func TestWorkoutRepository_Delete(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewWorkoutRepository(testDbPool)
	u := postgres.NewUserRepository(testDbPool)

	t.Run("Deletes workout successfully", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before deleting owned workout")

		workout := domain.Workout{
			UserId: user.Id,
			Title:  "Delete me",
		}
		err = r.Create(ctx, &workout)
		require.NoError(t, err, "Need workout before delete")

		err = r.Delete(ctx, workout.Id, user.Id)
		require.NoError(t, err, "Delete should work")

		var deletedAt time.Time
		testDbPool.QueryRow(ctx, `SELECT deleted_at FROM workouts WHERE id=$1`, workout.Id).Scan(&deletedAt)
		assert.NotNil(t, deletedAt, "DeletedAt should be filled after delete")
	})

	t.Run("Returns not found when workout not found", func(t *testing.T) {
		cleanTables(t)
		err := r.Delete(ctx, 99999, 1)
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Returns forbidden when workout is owned by another user", func(t *testing.T) {
		cleanTables(t)
		owner := domain.User{}
		err := u.Create(ctx, &owner)
		require.NoError(t, err, "Need owner user")
		otherUser := domain.User{}
		err = u.Create(ctx, &otherUser)
		require.NoError(t, err, "Need non-owner user")

		workout := domain.Workout{
			UserId: owner.Id,
			Title:  "Owner workout",
		}
		err = r.Create(ctx, &workout)
		require.NoError(t, err, "Need workout before delete")

		err = r.Delete(ctx, workout.Id, otherUser.Id)
		assert.ErrorIs(t, err, repository.ErrForbidden)
	})
}
