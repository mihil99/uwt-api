package postgres_test

import (
	"context"
	"log"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/config"
)

var testDbPool *pgxpool.Pool

func TestMain(m *testing.M) {
	ctx := context.Background()

	cfg := config.Get()
	testDbUrl := cfg.Database.ConnectionString
	if testDbUrl == "" {
		log.Fatal("DATABASE_CONNECTION_STRING not set in environment.")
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

	_, err := testDbPool.Exec(ctx, `TRUNCATE
		REFRESH_TOKENS,
		TRACKED_WORKOUT_ITEMS,
		TRACKED_WORKOUTS,
		WORKOUT_ITEMS,
		WORKOUTS,
		WORKOUT_SETS,
		WORKOUT_SETS_INFORMATION,
		EXERCISES,
		USERS
		RESTART IDENTITY CASCADE`)
	if err != nil {
		t.Fatalf("Failed to truncate tables %v\n", err)
	}
}
