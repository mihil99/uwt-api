package postgres_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/stretchr/testify/assert"
)

var testDbPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	testDbUrl := os.Getenv("PSQL_CONNECTION_STRING")
	if testDbUrl == "" {
		log.Fatal("PSQL_CONNECTION_STRING not set in environment.")
	}

	var err error
	testDbPool, err = pgxpool.New(ctx, testDbUrl)
	if err != nil {
		log.Fatalf("Unable to create test connection pool: %v\n", err)
	}
	defer testDbPool.Close()

	exitCode := m.Run()

	os.Exit(exitCode)
}

func cleanTables(t *testing.T) {
	ctx := context.Background()

	_, err := testDbPool.Exec(ctx, `TRUNCATE EXERCISES, WORKOUTS, USERS RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatalf("Failed to truncate tables %v\n", err)
	}
}

func TestExerciseRepository_Create(t *testing.T) {
	cleanTables(t)
	t.Run("[INTEGRATION]<exercise create> Not user sourced", func(t *testing.T) {

		repo := postgres.NewExerciseRepository(testDbPool)
		ctx := context.Background()

		newExercise := &domain.Exercise{
			UserId:      nil,
			Title:       "Test pushup",
			Description: nil,
			UserSourced: false,
		}

		err := repo.Create(ctx, newExercise)

		assert.NoError(t, err)

		assert.NotZero(t, newExercise.Id, "ID should be populated by the database")
		assert.NotZero(t, newExercise.CreatedAt, "CreatedAt should be populated")
		assert.NotZero(t, newExercise.UpdatedAt, "UpdatedAt should be populated")

		// 3c. Verify the data in the database *directly*
		var found domain.Exercise
		err = testDbPool.QueryRow(ctx,
			`SELECT id, user_id, title, description, user_sourced, created_at, updated_at
			FROM EXERCISES WHERE id = $1`,
			newExercise.Id,
		).Scan(
			&found.Id,
			&found.UserId,
			&found.Title,
			&found.Description,
			&found.UserSourced,
			&found.CreatedAt,
			&found.UpdatedAt,
		)
		assert.EqualValues(t, newExercise, &found, "Exercises are not the same.")
		assert.NoError(t, err)
	})

	// TODO: Create test user Sourced
}

func TestExerciseRepository_GetById(t *testing.T) {
	cleanTables(t)
	t.Run("[INTEGRATION]<exercise getById> base", func(t *testing.T) {
		repo := postgres.NewExerciseRepository(testDbPool)
		ctx := context.Background()

		newExercise := &domain.Exercise{
			UserId:      nil,
			Title:       "Test GetById Exercise",
			Description: nil,
			UserSourced: false,
		}

		err := repo.Create(ctx, newExercise)
		assert.NoError(t, err, "Failed creating Exercise during GetById test")
		assert.NotZero(t, newExercise.Id)

		found, err := repo.GetById(ctx, newExercise.Id)

		assert.NoError(t, err, "Failed finding exercise during getById test")
		assert.NotNil(t, found)
		assert.EqualValues(t, newExercise, found)
	})
	t.Run("[INTEGRATION]<exercise getById>non-existent exercise", func(t *testing.T) {
		// TODO: write test
		assert.True(t, true)
	})
}

func TestExerciseRepository_List(t *testing.T) {
	cleanTables(t)
	t.Run("[INTEGRATION]<exercise list>return full list", func(t *testing.T) {
		repo := postgres.NewExerciseRepository(testDbPool)
		ctx := context.Background()
		for i := range 50 {
			repo.Create(ctx, &domain.Exercise{
				Title:       fmt.Sprintf("Test exercise %d", i),
				Description: nil,
				UserSourced: false,
			})
		}

		results, err := repo.List(ctx, nil, nil)
		assert.NoError(t, err)
		for idx := range 50 {
			s := fmt.Sprintf("Test exercise %d", idx)
			result := results[idx]
			assert.Equal(t, s, result.Title)
		}
	})
}

func TestExerciseRepository_Update(t *testing.T) {
	cleanTables(t)
	t.Run("[INTEGRATION]<exercise update>base", func(t *testing.T) {
		repo := postgres.NewExerciseRepository(testDbPool)
		ctx := context.Background()

		exercise := domain.Exercise{
			UserId:      nil,
			Title:       "Original Title",
			Description: nil,
			UserSourced: false,
		}

		err := repo.Create(ctx, &exercise)
		if err != nil {
			t.Fatalf("Insert before update failed: %v\n", err)
		}

		newExercise := exercise
		newExercise.Title = "Updated Title"

		err = repo.Update(ctx, exercise.Id, &newExercise)
		if err != nil {
			t.Fatalf("Update operation failed: %v\n", err)
		}
		assert.Equal(t, "Updated Title", newExercise.Title, "Title doesn't match the title after direct update call")

		// Do another check straight to db
		foundNewExercise, err := repo.GetById(ctx, exercise.Id)
		if err != nil {
			t.Fatalf("Getting updated data failed: %v\n", err)
		}

		assert.EqualValues(t, newExercise, *foundNewExercise, "Values are not equal after updating")
	})
}

func TestExerciseRepository_Delete(t *testing.T) {
	cleanTables(t)
	t.Run("[INTEGRATION]<exercise delete>base", func(t *testing.T) {
		ctx := context.Background()
		repo := postgres.NewExerciseRepository(testDbPool)

		ex := domain.Exercise{
			UserId:      nil,
			Title:       "Exercise to delete",
			Description: nil,
			UserSourced: false,
		}

		err := repo.Create(ctx, &ex)
		if err != nil {
			t.Fatal("Created exercise to delete")
		}

		err = repo.Delete(ctx, ex.Id)
		assert.NoError(t, err, "Error deleting exercise")

		_, err = repo.GetById(ctx, ex.Id)
		assert.Error(t, err, "No error when getting deleted exercise")
	})
}
