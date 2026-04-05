package service_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/config"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/platform/logging"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/mihil99/uwt-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func atomicTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	cfg := config.Get()
	pool, err := pgxpool.New(context.Background(), cfg.Database.ConnectionString)
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return pool
}

func cleanAtomicTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `TRUNCATE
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
	require.NoError(t, err)
}

func createAtomicUser(t *testing.T, userRepo domain.UserRepository) uint64 {
	t.Helper()
	user := domain.User{}
	require.NoError(t, userRepo.Create(context.Background(), &user))
	return user.Id
}

func createAtomicExercise(t *testing.T, exerciseRepo domain.ExerciseRepository, userId uint64, title string) uint64 {
	t.Helper()
	exercise := domain.Exercise{
		UserId:       helpers.Uint64Ptr(userId),
		Title:        title,
		BodyPart:     domain.BodyPartChest,
		ExerciseType: domain.ExerciseTypeStrength,
		Equipment:    domain.EquipmentBarbell,
		IsPublic:     false,
	}
	require.NoError(t, exerciseRepo.Create(context.Background(), &exercise))
	return exercise.Id
}

func TestWorkoutService_CreateAtomicBySetType(t *testing.T) {
	pool := atomicTestPool(t)
	logger := logging.NewDiscard()

	workoutRepo := postgres.NewWorkoutRepository(pool)
	workoutItemRepo := postgres.NewWorkoutItemRepository(pool)
	setRepo := postgres.NewSetRepository(pool)
	userRepo := postgres.NewUserRepository(pool)
	exerciseRepo := postgres.NewExerciseRepository(pool)
	svc := service.NewWorkoutService(pool, workoutRepo, workoutItemRepo, setRepo, logger)

	tests := []struct {
		name       string
		setType    domain.SetType
		setPayload json.RawMessage
	}{
		{
			name:       "straight",
			setType:    domain.SetTypeStraight,
			setPayload: json.RawMessage(`{"sets":[{"reps":12,"weight":20}]}`),
		},
		{
			name:       "drop",
			setType:    domain.SetTypeDrop,
			setPayload: json.RawMessage(`{"initial":{"reps":10,"weight":30},"drops":[{"reps":8,"weight":20}]}`),
		},
		{
			name:       "pyramid",
			setType:    domain.SetTypePyramid,
			setPayload: json.RawMessage(`{"ascending":[{"reps":12,"weight":20},{"reps":10,"weight":25}],"descending":[{"reps":8,"weight":20}]}`),
		},
		{
			name:       "super",
			setType:    domain.SetTypeSuper,
			setPayload: json.RawMessage(`{"rounds":[{"exercise1":{"reps":12,"weight":20},"exercise2":{"reps":12,"weight":20}}]}`),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cleanAtomicTables(t, pool)

			userId := createAtomicUser(t, userRepo)
			exercise1Id := createAtomicExercise(t, exerciseRepo, userId, "Exercise A")
			exercise2Id := createAtomicExercise(t, exerciseRepo, userId, "Exercise B")

			ctx := domain.ContextWithUserID(context.Background(), userId)
			response, err := svc.Create(ctx, &domain.WorkoutCreate{
				Title: "Atomic Workout",
				Items: []domain.WorkoutItemCreateNested{
					{
						Exercise1Id: domain.Id(exercise1Id),
						Exercise2Id: helpers.DomainIdPtr(&exercise2Id),
						OrderIndex:  1,
						Set: domain.WorkoutItemSetConfigurationCreate{
							Type:           tt.setType,
							SetInformation: tt.setPayload,
						},
					},
				},
			})
			require.NoError(t, err)
			require.NotNil(t, response)
			require.Len(t, response.Items, 1)
			assert.Equal(t, domain.Id(userId), response.UserId)

			var workoutCount int
			require.NoError(t, pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM workouts WHERE user_id=$1 AND deleted_at IS NULL`, userId).Scan(&workoutCount))
			assert.Equal(t, 1, workoutCount)

			var itemCount int
			require.NoError(t, pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM workout_items WHERE workout_id=$1 AND deleted_at IS NULL`, uint64(response.Id)).Scan(&itemCount))
			assert.Equal(t, 1, itemCount)

			var dbSetType string
			require.NoError(t, pool.QueryRow(
				context.Background(),
				`
				SELECT wsi.type
				FROM workout_items wi
				JOIN workout_sets ws ON ws.id = wi.sets_id
				JOIN workout_sets_information wsi ON wsi.id = ws.set_information_id
				WHERE wi.workout_id = $1
				`,
				uint64(response.Id),
			).Scan(&dbSetType))
			assert.Equal(t, tt.setType.String(), dbSetType)
		})
	}
}

func TestWorkoutService_CreateAtomic_RollsBackOnFailure(t *testing.T) {
	pool := atomicTestPool(t)
	logger := logging.NewDiscard()

	workoutRepo := postgres.NewWorkoutRepository(pool)
	workoutItemRepo := postgres.NewWorkoutItemRepository(pool)
	setRepo := postgres.NewSetRepository(pool)
	userRepo := postgres.NewUserRepository(pool)
	exerciseRepo := postgres.NewExerciseRepository(pool)
	svc := service.NewWorkoutService(pool, workoutRepo, workoutItemRepo, setRepo, logger)

	cleanAtomicTables(t, pool)
	userId := createAtomicUser(t, userRepo)
	exercise1Id := createAtomicExercise(t, exerciseRepo, userId, "Valid Exercise")

	ctx := domain.ContextWithUserID(context.Background(), userId)
	response, err := svc.Create(ctx, &domain.WorkoutCreate{
		Title: "Rollback Workout",
		Items: []domain.WorkoutItemCreateNested{
			{
				Exercise1Id: domain.Id(exercise1Id),
				OrderIndex:  1,
				Set: domain.WorkoutItemSetConfigurationCreate{
					Type:           domain.SetTypeStraight,
					SetInformation: json.RawMessage(`{"sets":[{"reps":8,"weight":50}]}`),
				},
			},
			{
				Exercise1Id: domain.Id(999999), // non-existent to force failure
				OrderIndex:  2,
				Set: domain.WorkoutItemSetConfigurationCreate{
					Type:           domain.SetTypeStraight,
					SetInformation: json.RawMessage(`{"sets":[{"reps":6,"weight":60}]}`),
				},
			},
		},
	})
	assert.Error(t, err)
	assert.Nil(t, response)

	var workoutCount int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM workouts WHERE title='Rollback Workout'`).Scan(&workoutCount))
	assert.Equal(t, 0, workoutCount)

	var itemCount int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM workout_items`).Scan(&itemCount))
	assert.Equal(t, 0, itemCount)
}

func TestWorkoutService_GetById_ReturnsItemsWithSetDetails(t *testing.T) {
	pool := atomicTestPool(t)
	logger := logging.NewDiscard()

	workoutRepo := postgres.NewWorkoutRepository(pool)
	workoutItemRepo := postgres.NewWorkoutItemRepository(pool)
	setRepo := postgres.NewSetRepository(pool)
	userRepo := postgres.NewUserRepository(pool)
	exerciseRepo := postgres.NewExerciseRepository(pool)
	svc := service.NewWorkoutService(pool, workoutRepo, workoutItemRepo, setRepo, logger)

	cleanAtomicTables(t, pool)
	userId := createAtomicUser(t, userRepo)
	exercise1Id := createAtomicExercise(t, exerciseRepo, userId, "Exercise A")

	ctx := domain.ContextWithUserID(context.Background(), userId)
	created, err := svc.Create(ctx, &domain.WorkoutCreate{
		Title: "Full Read Workout",
		Items: []domain.WorkoutItemCreateNested{
			{
				Exercise1Id: domain.Id(exercise1Id),
				OrderIndex:  1,
				Set: domain.WorkoutItemSetConfigurationCreate{
					Type:           domain.SetTypeStraight,
					SetInformation: json.RawMessage(`{"sets":[{"reps":10,"weight":42}]}`),
				},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)

	full, err := svc.GetById(ctx, uint64(created.Id))
	require.NoError(t, err)
	require.NotNil(t, full)
	require.Len(t, full.Items, 1)

	item := full.Items[0]
	assert.Equal(t, domain.Id(exercise1Id), item.Exercise1Id)
	require.NotNil(t, item.Set)
	assert.Equal(t, domain.SetTypeStraight, item.Set.Type)
	assert.JSONEq(t, `{"sets":[{"reps":10,"weight":42}]}`, string(item.Set.SetInformation))
}

func TestWorkoutService_UpdateAtomic_ReplacesWorkoutItemsInOneRequest(t *testing.T) {
	pool := atomicTestPool(t)
	logger := logging.NewDiscard()

	workoutRepo := postgres.NewWorkoutRepository(pool)
	workoutItemRepo := postgres.NewWorkoutItemRepository(pool)
	setRepo := postgres.NewSetRepository(pool)
	userRepo := postgres.NewUserRepository(pool)
	exerciseRepo := postgres.NewExerciseRepository(pool)
	svc := service.NewWorkoutService(pool, workoutRepo, workoutItemRepo, setRepo, logger)

	cleanAtomicTables(t, pool)
	userId := createAtomicUser(t, userRepo)
	exercise1Id := createAtomicExercise(t, exerciseRepo, userId, "Exercise A")
	exercise2Id := createAtomicExercise(t, exerciseRepo, userId, "Exercise B")
	exercise3Id := createAtomicExercise(t, exerciseRepo, userId, "Exercise C")

	ctx := domain.ContextWithUserID(context.Background(), userId)
	created, err := svc.Create(ctx, &domain.WorkoutCreate{
		Title: "Replaceable Workout",
		Items: []domain.WorkoutItemCreateNested{
			{
				Exercise1Id: domain.Id(exercise1Id),
				OrderIndex:  1,
				Set: domain.WorkoutItemSetConfigurationCreate{
					Type:           domain.SetTypeStraight,
					SetInformation: json.RawMessage(`{"sets":[{"reps":10,"weight":30}]}`),
				},
			},
			{
				Exercise1Id: domain.Id(exercise2Id),
				OrderIndex:  2,
				Set: domain.WorkoutItemSetConfigurationCreate{
					Type:           domain.SetTypeStraight,
					SetInformation: json.RawMessage(`{"sets":[{"reps":8,"weight":40}]}`),
				},
			},
		},
	})
	require.NoError(t, err)
	require.NotNil(t, created)
	require.Len(t, created.Items, 2)

	newItems := []domain.WorkoutItemCreateNested{
		{
			Exercise1Id: domain.Id(exercise3Id),
			OrderIndex:  1,
			Set: domain.WorkoutItemSetConfigurationCreate{
				Type:           domain.SetTypeDrop,
				SetInformation: json.RawMessage(`{"initial":{"reps":10,"weight":50},"drops":[{"reps":8,"weight":40}]}`),
			},
		},
	}

	updated, err := svc.Update(ctx, uint64(created.Id), &domain.WorkoutUpdate{
		Title: helpers.StrPtr("Updated Workout"),
		Items: &newItems,
	})
	require.NoError(t, err)
	require.NotNil(t, updated)
	assert.Equal(t, "Updated Workout", updated.Title)
	require.Len(t, updated.Items, 1)
	assert.Equal(t, domain.Id(exercise3Id), updated.Items[0].Exercise1Id)
	require.NotNil(t, updated.Items[0].Set)
	assert.Equal(t, domain.SetTypeDrop, updated.Items[0].Set.Type)

	var activeItems int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM workout_items WHERE workout_id = $1 AND deleted_at IS NULL`, uint64(created.Id)).Scan(&activeItems))
	assert.Equal(t, 1, activeItems)

	var deletedItems int
	require.NoError(t, pool.QueryRow(context.Background(), `SELECT COUNT(*) FROM workout_items WHERE workout_id = $1 AND deleted_at IS NOT NULL`, uint64(created.Id)).Scan(&deletedItems))
	assert.Equal(t, 2, deletedItems)
}
