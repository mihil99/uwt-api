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

func seedTestDbExercise(t *testing.T) ([]domain.Exercise, error) {
	ctx := context.Background()
	const insertCount = 100

	queryStr := `
		INSERT INTO EXERCISES (user_id, title, description, is_public)
		VALUES (@user_id, @title, @description, @is_public)
		RETURNING *
	`

	batch := &pgx.Batch{}

	for i := range insertCount {
		batch.Queue(queryStr, pgx.NamedArgs{
			"user_id":     nil,
			"title":       fmt.Sprintf("Exercise %d", i),
			"description": nil,
			"is_public":   false,
		})
	}

	br := testDbPool.SendBatch(ctx, batch)
	defer br.Close()

	insertedExercises := make([]domain.Exercise, 0, insertCount)

	for range insertCount {
		rows, err := br.Query()
		if err != nil {
			t.Fatalf("Error while setting up db: %v\n", err)
		}
		insertedEx, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
		if err != nil {
			t.Fatalf("Error while setting up db: %v\n", err)
		}
		insertedExercises = append(insertedExercises, insertedEx)
	}

	if err := br.Close(); err != nil {
		return nil, err
	}
	return insertedExercises, nil
}

func TestExerciseRepository_Create(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewExerciseRepository(testDbPool)
	u := postgres.NewUserRepository(testDbPool)

	t.Run("Creating not-userSourced exercise.", func(t *testing.T) {
		cleanTables(t)

		ex := domain.Exercise{
			UserId:      nil,
			Title:       "Test exercise",
			Description: nil,
			IsPublic:    false,
		}
		err := r.Create(ctx, &ex)

		require.NoError(t, err, "Expecting no error when inserting a valid exercise")
		assert.NotNil(t, ex.Id, "Expecting id to be filled in after inserting")

		foundEx, err := r.GetById(ctx, ex.Id)
		require.NoError(t, err, "We need to get the exercise from the db directly after creation")
		assert.EqualValues(t, ex, *foundEx, "Expecting values to be equal between db, and modified exercise after insert")
	})
	t.Run("Creating userSourced exercise.", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Failed while creating User for create tests")

		ex := domain.Exercise{
			UserId:      &user.Id,
			Title:       "User created exercise",
			Description: nil,
			IsPublic:    true,
		}
		err = r.Create(ctx, &ex)

		require.NoError(t, err, "Create operation shouldn't throw error")
		assert.NotNil(t, ex.Id, "Id should be filled in after creation")

		foundEx, err := r.GetById(ctx, ex.Id)
		require.NoError(t, err, "Failed getting exercise after creation")
		assert.EqualValues(t, ex, *foundEx, "Created and found exercises should be the same")
	})
	t.Run("Returns error when title is empty", func(t *testing.T) {
		cleanTables(t)
		ex := domain.Exercise{
			UserId:      nil,
			Title:       "",
			Description: nil,
			IsPublic:    true,
		}

		err := r.Create(ctx, &ex)
		assert.Error(t, err, "Should throw error")
	})
	t.Run("Handles optional description field", func(t *testing.T) {
		cleanTables(t)
		ex := domain.Exercise{
			UserId:      nil,
			Title:       "Test exercise",
			Description: helpers.StrPtr("Test description"),
			IsPublic:    true,
		}

		err := r.Create(ctx, &ex)
		require.NoError(t, err, "Creation of exercise should work")
		assert.NotNil(t, ex.Id, "Id field should be filled in after creation")

		foundEx, err := r.GetById(ctx, ex.Id)
		require.NoError(t, err, "No exercise found after creation")
		require.NotNil(t, foundEx, "No exercise found after creation")

		assert.Equal(t, ex.Description, foundEx.Description)
	})
	t.Run("Populates timestamps automatically", func(t *testing.T) {
		cleanTables(t)
		beforeCreationTime := time.Now()
		ex := domain.Exercise{
			UserId:      nil,
			Title:       "Test exercise",
			Description: nil,
			IsPublic:    true,
		}

		err := r.Create(ctx, &ex)
		require.NoError(t, err, "Creation of exercise should work")
		assert.NotNil(t, ex.Id, "Id field should be filled in after creation")
		assert.NotNil(t, ex.CreatedAt, "CreatedAt field should be filled in after creation")
		assert.NotNil(t, ex.UpdatedAt, "UpdatedAt field should be filled in after creation")
		assert.Nil(t, ex.DeletedAt, "DeletedAt field should be nil in after creation")

		foundEx, err := r.GetById(ctx, ex.Id)
		require.NoError(t, err, "No exercise found after creation")
		assert.NotNil(t, foundEx.CreatedAt, "CreatedAt field should be filled in in database")
		assert.NotNil(t, foundEx.UpdatedAt, "UpdatedAt field should be filled in in database")
		assert.Nil(t, foundEx.DeletedAt, "DeletedAt field should be nil")
		assert.Less(t, beforeCreationTime, foundEx.CreatedAt, "Db time should be after start of test time")
		assert.Less(t, beforeCreationTime, foundEx.UpdatedAt, "Db time should be after start of test time")
		assert.Equal(t, foundEx.CreatedAt, foundEx.UpdatedAt, "When creating exercise, createdAt and updatedAt should be equal")
	})
	t.Run("Persists enum metadata fields", func(t *testing.T) {
		cleanTables(t)

		ex := domain.Exercise{
			Title:        "Metadata exercise",
			BodyPart:     domain.BodyPartBack,
			ExerciseType: domain.ExerciseTypeStrength,
			Equipment:    domain.EquipmentDumbbell,
			IsPublic:     true,
		}
		err := r.Create(ctx, &ex)
		require.NoError(t, err, "Creation with metadata should work")

		foundEx, err := r.GetById(ctx, ex.Id)
		require.NoError(t, err, "No exercise found after creation")
		require.NotNil(t, foundEx, "No exercise found after creation")

		assert.Equal(t, domain.BodyPartBack, foundEx.BodyPart)
		assert.Equal(t, domain.ExerciseTypeStrength, foundEx.ExerciseType)
		assert.Equal(t, domain.EquipmentDumbbell, foundEx.Equipment)
	})
}

func TestExerciseRepository_GetById(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewExerciseRepository(testDbPool)
	t.Run("Returns exercise if valid id", func(t *testing.T) {
		cleanTables(t)
		ex := domain.Exercise{
			Title:       "Test exercise",
			Description: nil,
			IsPublic:    true,
		}
		err := r.Create(ctx, &ex)
		require.NoError(t, err, "Failed creating exercise for testing")

		foundEx, err := r.GetById(ctx, ex.Id)
		assert.NoError(t, err, "Error while retrieving exercise")
		assert.EqualValues(t, ex, *foundEx)
	})
	t.Run("Returns error if exercise not found", func(t *testing.T) {
		cleanTables(t)
		ex, err := r.GetById(ctx, 99999)
		assert.Nil(t, ex, "Found exercise should be nil")
		assert.Error(t, err, "Error should be thrown if not found")
	})
	t.Run("Returns error when id not valid", func(t *testing.T) {
		cleanTables(t)
		ex, err := r.GetById(ctx, 0)
		assert.Nil(t, ex, "Found exercise should be nil")
		assert.Error(t, err, "Error should be thrown if not found")
	})
}

func TestExerciseRepository_List(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewExerciseRepository(testDbPool)
	t.Run("Returns all exercises from in default case: 1 - 50", func(t *testing.T) {
		cleanTables(t)
		_, err := seedTestDbExercise(t)
		require.NoError(t, err, "Error seeding test exercises")
		exercises, err := r.List(ctx, nil, nil)
		require.NoError(t, err, "Error fetching list of exercises")
		assert.Len(t, exercises, 50)
		for i, exercise := range exercises {
			assert.Equal(t, fmt.Sprintf("Exercise %d", i), exercise.Title)
		}
	})
	t.Run("Returns exercises with right offset and limit", func(t *testing.T) {
		cleanTables(t)
		_, err := seedTestDbExercise(t)
		require.NoError(t, err, "Error seeding test exercises")
		exercises, err := r.List(ctx, helpers.UintPtr(20), helpers.UintPtr(10))
		require.NoError(t, err, "Error fetching list of exercises")
		require.NotNil(t, exercises, "Exercises should be returned after fetching list")
		assert.Len(t, exercises, 20)
		for i, exercise := range exercises {
			assert.Equal(t, fmt.Sprintf("Exercise %d", i+10), exercise.Title)
		}
	})
	t.Run("Returns empty list if no exercises found", func(t *testing.T) {
		cleanTables(t)
		exercises, err := r.List(ctx, helpers.UintPtr(50), helpers.UintPtr(200000))
		require.NoError(t, err, "No results should return empty list")
		require.NotNil(t, exercises, "No results should return empty list")
		assert.Len(t, exercises, 0, "Length of results should be 0")
	})
	t.Run("Orders results consistently by id", func(t *testing.T) {
		cleanTables(t)
		_, err := seedTestDbExercise(t)
		require.NoError(t, err, "Error seeding test exercises")
		exercises, err := r.List(ctx, nil, nil)
		require.NoError(t, err, "Should return exercises")
		require.NotNil(t, exercises, "Should return exercises")
		assert.Len(t, exercises, 50, "Length of results should be 50")
		assert.True(t, sort.SliceIsSorted(exercises, func(i, j int) bool {
			return exercises[i].Id < exercises[j].Id
		}))
	})
}

func TestExerciseRepository_Update(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewExerciseRepository(testDbPool)
	u := postgres.NewUserRepository(testDbPool)
	t.Run("Updates exercise fields successfully", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before updating owned exercise")

		ex := domain.Exercise{
			UserId:      &user.Id,
			Title:       "Test exercise",
			Description: nil,
			IsPublic:    false,
		}
		err = r.Create(ctx, &ex)
		require.NoError(t, err, "Need exercise before updating")
		require.NotNil(t, ex.Id, "Need exercise id for update")

		exPatch := domain.ExercisePatch{
			Title:       nil,
			Description: helpers.StrPtr("New description"),
			IsPublic:    helpers.BoolPtr(true),
		}
		updatedExercise, err := r.Update(ctx, ex.Id, user.Id, &exPatch)
		require.NoError(t, err, "Update operation should work")
		require.NotNil(t, updatedExercise, "Updated exercise should not be nil")
		assert.Equal(t, exPatch.Description, updatedExercise.Description)

		foundEx, err := r.GetById(ctx, ex.Id)
		require.NoError(t, err, "Need to check database values after update")
		assert.EqualValues(t, updatedExercise, foundEx)
	})
	t.Run("Returns error when exercise not found", func(t *testing.T) {
		cleanTables(t)
		exUpdate := domain.ExercisePatch{}
		updatedExercise, err := r.Update(ctx, 99999, 1, &exUpdate)
		assert.Error(t, err, "Should return error for non-existent exercise")
		assert.Nil(t, updatedExercise, "UpdatedExercise should be nil for non-existent exercise id")
	})

	t.Run("Clears description when requested", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before updating owned exercise")

		ex := domain.Exercise{
			UserId:      &user.Id,
			Title:       "Test exercise",
			Description: helpers.StrPtr("to-clear"),
			IsPublic:    false,
		}
		err = r.Create(ctx, &ex)
		require.NoError(t, err, "Need exercise before updating")

		exPatch := domain.ExercisePatch{
			ClearDescription: true,
		}
		updatedExercise, err := r.Update(ctx, ex.Id, user.Id, &exPatch)
		require.NoError(t, err, "Update operation should work")
		assert.Nil(t, updatedExercise.Description)
	})

	t.Run("Keeps description unchanged when omitted", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before updating owned exercise")

		ex := domain.Exercise{
			UserId:      &user.Id,
			Title:       "Test exercise",
			Description: helpers.StrPtr("unchanged"),
			IsPublic:    false,
		}
		err = r.Create(ctx, &ex)
		require.NoError(t, err, "Need exercise before updating")

		exPatch := domain.ExercisePatch{}
		updatedExercise, err := r.Update(ctx, ex.Id, user.Id, &exPatch)
		require.NoError(t, err, "Update operation should work")
		require.NotNil(t, updatedExercise.Description)
		assert.Equal(t, "unchanged", *updatedExercise.Description)
	})
	t.Run("Updates enum metadata fields when provided", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before updating owned exercise")

		ex := domain.Exercise{
			UserId:       &user.Id,
			Title:        "Test exercise",
			BodyPart:     domain.BodyPartChest,
			ExerciseType: domain.ExerciseTypeStrength,
			Equipment:    domain.EquipmentBarbell,
			IsPublic:     false,
		}
		err = r.Create(ctx, &ex)
		require.NoError(t, err, "Need exercise before updating")

		bodyPart := domain.BodyPartLegs
		exerciseType := domain.ExerciseTypePlyometric
		equipment := domain.EquipmentMachine

		exPatch := domain.ExercisePatch{
			BodyPart:     &bodyPart,
			ExerciseType: &exerciseType,
			Equipment:    &equipment,
		}
		updatedExercise, err := r.Update(ctx, ex.Id, user.Id, &exPatch)
		require.NoError(t, err, "Update operation should work")
		require.NotNil(t, updatedExercise, "Updated exercise should not be nil")
		assert.Equal(t, bodyPart, updatedExercise.BodyPart)
		assert.Equal(t, exerciseType, updatedExercise.ExerciseType)
		assert.Equal(t, equipment, updatedExercise.Equipment)

		foundEx, err := r.GetById(ctx, ex.Id)
		require.NoError(t, err, "Need to check database values after update")
		assert.Equal(t, bodyPart, foundEx.BodyPart)
		assert.Equal(t, exerciseType, foundEx.ExerciseType)
		assert.Equal(t, equipment, foundEx.Equipment)
	})
}

func TestExerciseRepository_Delete(t *testing.T) {
	ctx := context.Background()
	r := postgres.NewExerciseRepository(testDbPool)
	u := postgres.NewUserRepository(testDbPool)
	t.Run("Deletes exercise successfully", func(t *testing.T) {
		cleanTables(t)
		user := domain.User{}
		err := u.Create(ctx, &user)
		require.NoError(t, err, "Need user before deleting owned exercise")

		ex := domain.Exercise{
			UserId:      &user.Id,
			Title:       "Test exercise",
			Description: nil,
			IsPublic:    false,
		}
		err = r.Create(ctx, &ex)
		require.NoError(t, err, "Failed creating exercise to delete")
		require.NotNil(t, ex.Id, "Created exercise should have an Id")

		err = r.Delete(ctx, ex.Id, user.Id)
		require.NoError(t, err, "Deleting exercise should work")

		// Using direct db query since GetById will filter on deleted_at = null
		var deletedAt time.Time
		testDbPool.QueryRow(ctx, `SELECT deleted_at FROM exercises WHERE id=$1`, ex.Id).Scan(&deletedAt)

		assert.NotNil(t, deletedAt, "DeletedAt should be filled in, and exercise should still exist in db")
	})
	t.Run("Returns error when exercise not found", func(t *testing.T) {
		cleanTables(t)
		err := r.Delete(ctx, 99999, 1)
		assert.Error(t, err, "Delete shouldn't work on non-existent exercise")
	})
	t.Run("Returns error when id is invalid", func(t *testing.T) {
		cleanTables(t)
		err := r.Delete(ctx, 0, 1)
		assert.Error(t, err, "Delete shouldn't work on invalid exerciseId")
	})
}

func TestExerciseRepository_WithTx(t *testing.T) {
	ctx := context.Background()
	baseRepo := postgres.NewExerciseRepository(testDbPool)

	t.Run("Rolls back writes when transaction is rolled back", func(t *testing.T) {
		cleanTables(t)

		tx, err := testDbPool.Begin(ctx)
		require.NoError(t, err, "Failed to begin transaction")

		txRepo := baseRepo.WithTx(tx)
		ex := domain.Exercise{
			Title:        "Rollback exercise",
			BodyPart:     domain.BodyPartBack,
			ExerciseType: domain.ExerciseTypeStrength,
			Equipment:    domain.EquipmentBarbell,
			IsPublic:     false,
		}
		err = txRepo.Create(ctx, &ex)
		require.NoError(t, err, "Create in transaction should work")

		err = tx.Rollback(ctx)
		require.NoError(t, err, "Rollback should work")

		foundEx, err := baseRepo.GetById(ctx, ex.Id)
		assert.Nil(t, foundEx, "Exercise should not exist after rollback")
		assert.ErrorIs(t, err, repository.ErrNotFound)
	})

	t.Run("Persists writes when transaction is committed", func(t *testing.T) {
		cleanTables(t)

		tx, err := testDbPool.Begin(ctx)
		require.NoError(t, err, "Failed to begin transaction")

		txRepo := baseRepo.WithTx(tx)
		ex := domain.Exercise{
			Title:        "Committed exercise",
			BodyPart:     domain.BodyPartLegs,
			ExerciseType: domain.ExerciseTypePlyometric,
			Equipment:    domain.EquipmentMachine,
			IsPublic:     true,
		}
		err = txRepo.Create(ctx, &ex)
		require.NoError(t, err, "Create in transaction should work")

		err = tx.Commit(ctx)
		require.NoError(t, err, "Commit should work")

		foundEx, err := baseRepo.GetById(ctx, ex.Id)
		require.NoError(t, err, "Exercise should exist after commit")
		require.NotNil(t, foundEx, "Exercise should exist after commit")
		assert.Equal(t, ex.Title, foundEx.Title)
		assert.Equal(t, ex.BodyPart, foundEx.BodyPart)
		assert.Equal(t, ex.ExerciseType, foundEx.ExerciseType)
		assert.Equal(t, ex.Equipment, foundEx.Equipment)
		assert.Equal(t, ex.IsPublic, foundEx.IsPublic)
	})
}
