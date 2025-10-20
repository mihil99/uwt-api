package postgres_test

import (
	"context"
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
		`SELECT id, userId, title, description, userSourced, createdAt, updatedAt
		FROM exercises WHERE id = $1`,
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
}
