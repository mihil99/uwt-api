package postgres_test

import (
	"context"
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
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

func seedTestDb(t *testing.T) ([]domain.Exercise, error) {
	ctx := context.Background()
	const insertCount = 100

	queryStr := `
		INSERT INTO EXERCISES (user_id, title, description, user_sourced)
		VALUES (@user_id, title, description, user_sourced)
		RETURNING *
	`

	batch := &pgx.Batch{}

	for i := range insertCount {
		batch.Queue(queryStr, pgx.NamedArgs{
			"user_id":      nil,
			"title":        fmt.Sprintf("Exercise %d", i),
			"description":  nil,
			"user_sourced": false,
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
	t.Run("Creating not-userSourced exercise.", func(t *testing.T) {
		cleanTables(t)

		ex := domain.Exercise{
			UserId:      nil,
			Title:       "Test exercise",
			Description: nil,
			UserSourced: false,
		}
		err := r.Create(ctx, &ex)

		assert.NoError(t, err, "Expecting no error when inserting a valid exercise")
		assert.NotNil(t, ex.Id, "Expecting id to be filled in after inserting")

		rows, err := testDbPool.Query(ctx, `SELECT * FROM EXERCISES WHERE id=@id`, pgx.NamedArgs{
			"id": ex.Id,
		})
		foundEx, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Exercise])
		assert.EqualValues(t, ex, foundEx, "Expecting values to be equal between db, and modified exercise after insert")
	})
	t.Run("Creating userSourced exercise.", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Returns error when title is empty", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Returns error when title is empty", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Handles optional description field", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Populates timestamps automatically", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
}

func TestExerciseRepository_GetById(t *testing.T) {
	cleanTables(t)
	t.Run("Returns exercise if valid id", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Returns error if exercise not found", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Returns error when id not valid", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
}

func TestExerciseRepository_List(t *testing.T) {
	cleanTables(t)
	t.Run("Returns all exercises from in default case: 1 - 50", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Returns exercises with right offset and limit", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Returns empty list if no exercises found", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Returns empty list if no exercises found", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Orders results consistently by id", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
}

func TestExerciseRepository_Update(t *testing.T) {
	cleanTables(t)
	t.Run("Updates exercise fiels succesfully", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Updates only provided fields (and updatedAt)", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Returns error when exercise not found", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Prevents changing userId", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
}

func TestExerciseRepository_Delete(t *testing.T) {
	cleanTables(t)
	t.Run("Deletes exercise succesfully", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Returns error when exercise not found", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Returns error id is invalid", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
	t.Run("Prevents deleting exercise used elsewhere", func(t *testing.T) {
		assert.True(t, false, "False testing stub")
	})
}
