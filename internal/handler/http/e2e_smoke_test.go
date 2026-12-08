package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mihil99/uwt-api/internal/config"
	"github.com/mihil99/uwt-api/internal/domain"
	httproutes "github.com/mihil99/uwt-api/internal/handler/http"
	"github.com/mihil99/uwt-api/internal/platform/logging"
	"github.com/mihil99/uwt-api/internal/platform/obfuscation"
	"github.com/mihil99/uwt-api/internal/repository/postgres"
	"github.com/mihil99/uwt-api/internal/service"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPISmokeFlow(t *testing.T) {
	cfg := config.Get()
	require.NoError(t, obfuscation.InitObfuscator(cfg.Obfuscation.Prime, cfg.Obfuscation.Xor))

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.Database.ConnectionString)
	require.NoError(t, err)
	t.Cleanup(pool.Close)

	cleanSmokeTables(t, pool)
	t.Cleanup(func() {
		cleanSmokeTables(t, pool)
	})

	router := buildSmokeRouter(pool)
	email := fmt.Sprintf("smoke-%d@example.com", time.Now().UnixNano())

	register := performJSON(router, http.MethodPost, "/v1/register", map[string]any{
		"email":    email,
		"password": "password123",
	}, "")
	require.Equal(t, http.StatusCreated, register.Code)

	login := performJSON(router, http.MethodPost, "/v1/login", map[string]any{
		"email":    email,
		"password": "password123",
	}, "")
	require.Equal(t, http.StatusOK, login.Code)

	var tokenPair domain.TokenPairResponse
	require.NoError(t, json.Unmarshal(login.Body.Bytes(), &tokenPair))
	require.NotEmpty(t, tokenPair.Token)

	exercise := performJSON(router, http.MethodPost, "/v1/exercises", map[string]any{
		"title":         "Smoke Bench Press",
		"body_part":     domain.BodyPartChest,
		"exercise_type": domain.ExerciseTypeStrength,
		"equipment":     domain.EquipmentBarbell,
		"is_public":     false,
	}, tokenPair.Token)
	require.Equal(t, http.StatusCreated, exercise.Code, exercise.Body.String())

	var exerciseResponse domain.ExerciseResponse
	require.NoError(t, json.Unmarshal(exercise.Body.Bytes(), &exerciseResponse))
	require.NotZero(t, exerciseResponse.Id)

	exerciseSearch := performJSON(router, http.MethodGet, "/v1/exercises?search=Bench&body_part=CHEST&exercise_type=STRENGTH&equipment=BARBELL", nil, "")
	require.Equal(t, http.StatusOK, exerciseSearch.Code, exerciseSearch.Body.String())

	var exerciseSearchResponse []domain.ExerciseResponse
	require.NoError(t, json.Unmarshal(exerciseSearch.Body.Bytes(), &exerciseSearchResponse))
	require.Len(t, exerciseSearchResponse, 1)
	assert.Equal(t, exerciseResponse.Id, exerciseSearchResponse[0].Id)

	setPayload := map[string]any{
		"setType": domain.SetTypeStraight,
		"setInformation": map[string]any{
			"sets": []map[string]any{
				{"reps": 10, "weight": 40},
			},
		},
	}
	set := performJSON(router, http.MethodPost, "/v1/sets", setPayload, "")
	require.Equal(t, http.StatusCreated, set.Code, set.Body.String())

	var setResponse domain.SetResponse
	require.NoError(t, json.Unmarshal(set.Body.Bytes(), &setResponse))
	require.NotZero(t, setResponse.Id)

	workout := performJSON(router, http.MethodPost, "/v1/workouts", map[string]any{
		"title":     "Smoke Push Day",
		"is_public": true,
	}, tokenPair.Token)
	require.Equal(t, http.StatusCreated, workout.Code, workout.Body.String())

	var workoutResponse domain.WorkoutResponse
	require.NoError(t, json.Unmarshal(workout.Body.Bytes(), &workoutResponse))
	require.NotZero(t, workoutResponse.Id)

	workoutItem := performJSON(router, http.MethodPost, "/v1/workouts/"+smokeObfuscatedID(uint64(workoutResponse.Id))+"/items", &domain.WorkoutItemCreate{
		Exercise1Id: exerciseResponse.Id,
		OrderIndex:  1,
		SetsId:      setResponse.Id,
	}, tokenPair.Token)
	require.Equal(t, http.StatusCreated, workoutItem.Code, workoutItem.Body.String())

	var workoutItemResponse domain.WorkoutItemResponse
	require.NoError(t, json.Unmarshal(workoutItem.Body.Bytes(), &workoutItemResponse))
	require.NotZero(t, workoutItemResponse.Id)

	secondWorkoutItem := performJSON(router, http.MethodPost, "/v1/workouts/"+smokeObfuscatedID(uint64(workoutResponse.Id))+"/items", &domain.WorkoutItemCreate{
		Exercise1Id: exerciseResponse.Id,
		OrderIndex:  2,
		SetsId:      setResponse.Id,
	}, tokenPair.Token)
	require.Equal(t, http.StatusCreated, secondWorkoutItem.Code, secondWorkoutItem.Body.String())

	var secondWorkoutItemResponse domain.WorkoutItemResponse
	require.NoError(t, json.Unmarshal(secondWorkoutItem.Body.Bytes(), &secondWorkoutItemResponse))
	require.NotZero(t, secondWorkoutItemResponse.Id)

	reorder := performJSON(router, http.MethodPatch, "/v1/workouts/"+smokeObfuscatedID(uint64(workoutResponse.Id))+"/items/reorder", &domain.WorkoutReorderItems{
		ItemIds: []domain.Id{secondWorkoutItemResponse.Id, workoutItemResponse.Id},
	}, tokenPair.Token)
	require.Equal(t, http.StatusOK, reorder.Code, reorder.Body.String())

	var reorderedItems []domain.WorkoutItemResponse
	require.NoError(t, json.Unmarshal(reorder.Body.Bytes(), &reorderedItems))
	require.Len(t, reorderedItems, 2)
	assert.Equal(t, secondWorkoutItemResponse.Id, reorderedItems[0].Id)
	assert.EqualValues(t, 1, reorderedItems[0].OrderIndex)
	assert.Equal(t, workoutItemResponse.Id, reorderedItems[1].Id)
	assert.EqualValues(t, 2, reorderedItems[1].OrderIndex)

	publicWorkouts := performJSON(router, http.MethodGet, "/v1/workouts/public", nil, "")
	require.Equal(t, http.StatusOK, publicWorkouts.Code, publicWorkouts.Body.String())

	var publicWorkoutResponses []domain.WorkoutResponse
	require.NoError(t, json.Unmarshal(publicWorkouts.Body.Bytes(), &publicWorkoutResponses))
	require.Len(t, publicWorkoutResponses, 1)
	assert.Equal(t, workoutResponse.Id, publicWorkoutResponses[0].Id)
	assert.True(t, publicWorkoutResponses[0].IsPublic)

	filteredWorkouts := performJSON(router, http.MethodGet, "/v1/workouts?is_public=true", nil, tokenPair.Token)
	require.Equal(t, http.StatusOK, filteredWorkouts.Code, filteredWorkouts.Body.String())

	var filteredWorkoutResponses []domain.WorkoutResponse
	require.NoError(t, json.Unmarshal(filteredWorkouts.Body.Bytes(), &filteredWorkoutResponses))
	require.Len(t, filteredWorkoutResponses, 1)
	assert.Equal(t, workoutResponse.Id, filteredWorkoutResponses[0].Id)

	copiedWorkout := performJSON(router, http.MethodPost, "/v1/workouts/"+smokeObfuscatedID(uint64(workoutResponse.Id))+"/copy", nil, tokenPair.Token)
	require.Equal(t, http.StatusCreated, copiedWorkout.Code, copiedWorkout.Body.String())

	var copiedWorkoutResponse domain.WorkoutResponse
	require.NoError(t, json.Unmarshal(copiedWorkout.Body.Bytes(), &copiedWorkoutResponse))
	require.NotZero(t, copiedWorkoutResponse.Id)
	require.Len(t, copiedWorkoutResponse.Items, 2)
	assert.False(t, copiedWorkoutResponse.IsPublic)

	trackedWorkout := performJSON(router, http.MethodPost, "/v1/tracked-workouts", &domain.TrackedWorkoutCreate{
		WorkoutId: &workoutResponse.Id,
	}, tokenPair.Token)
	require.Equal(t, http.StatusCreated, trackedWorkout.Code, trackedWorkout.Body.String())

	var trackedWorkoutResponse domain.TrackedWorkoutCreateResponse
	require.NoError(t, json.Unmarshal(trackedWorkout.Body.Bytes(), &trackedWorkoutResponse))
	require.NotZero(t, trackedWorkoutResponse.Id)

	trackedItems := performJSON(router, http.MethodGet, "/v1/tracked-workouts/"+smokeObfuscatedID(uint64(trackedWorkoutResponse.Id))+"/items", nil, tokenPair.Token)
	require.Equal(t, http.StatusOK, trackedItems.Code, trackedItems.Body.String())

	var trackedItemResponses []domain.TrackedWorkoutItemResponse
	require.NoError(t, json.Unmarshal(trackedItems.Body.Bytes(), &trackedItemResponses))
	require.Len(t, trackedItemResponses, 2)

	trackingInformation := json.RawMessage(`{"planned":{"sets":[{"reps":10,"weight":40}]},"actual":{"sets":[{"reps":9,"weight":40}]}}`)
	updateTrackedItem := performJSON(router, http.MethodPatch, "/v1/tracked-workout-items/"+smokeObfuscatedID(uint64(trackedItemResponses[0].Id)), &domain.TrackedWorkoutItemUpdate{
		TrackingInformation: &trackingInformation,
	}, tokenPair.Token)
	require.Equal(t, http.StatusOK, updateTrackedItem.Code, updateTrackedItem.Body.String())

	deleteTrackedItem := performJSON(router, http.MethodDelete, "/v1/tracked-workout-items/"+smokeObfuscatedID(uint64(trackedItemResponses[0].Id)), nil, tokenPair.Token)
	require.Equal(t, http.StatusNoContent, deleteTrackedItem.Code, deleteTrackedItem.Body.String())

	createTrackedItem := performJSON(router, http.MethodPost, "/v1/tracked-workouts/"+smokeObfuscatedID(uint64(trackedWorkoutResponse.Id))+"/items", &domain.TrackedWorkoutItemCreate{
		WorkoutItemId: workoutItemResponse.Id,
	}, tokenPair.Token)
	require.Equal(t, http.StatusCreated, createTrackedItem.Code, createTrackedItem.Body.String())

	list := performJSON(router, http.MethodGet, "/v1/workouts", nil, tokenPair.Token)
	require.Equal(t, http.StatusOK, list.Code, list.Body.String())

	var listedWorkouts []domain.WorkoutResponse
	require.NoError(t, json.Unmarshal(list.Body.Bytes(), &listedWorkouts))
	require.Len(t, listedWorkouts, 2)

	deleteWorkout := performJSON(router, http.MethodDelete, "/v1/workouts/"+smokeObfuscatedID(uint64(workoutResponse.Id)), nil, tokenPair.Token)
	require.Equal(t, http.StatusNoContent, deleteWorkout.Code, deleteWorkout.Body.String())
}

func buildSmokeRouter(pool *pgxpool.Pool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	logger := logging.NewDiscard()

	workoutRepository := postgres.NewWorkoutRepository(pool)
	workoutItemRepository := postgres.NewWorkoutItemRepository(pool)
	trackedWorkoutRepository := postgres.NewTrackedWorkoutRepository(pool)
	trackedWorkoutItemRepository := postgres.NewTrackedWorkoutItemRepository(pool)
	setRepository := postgres.NewSetRepository(pool)
	exerciseRepository := postgres.NewExerciseRepository(pool)
	authRepository := postgres.NewAuthRepository(pool)
	userRepository := postgres.NewUserRepository(pool)

	workoutService := service.NewWorkoutService(pool, workoutRepository, workoutItemRepository, setRepository, logger)
	workoutItemService := service.NewWorkoutItemService(workoutItemRepository, logger)
	trackedWorkoutService := service.NewTrackedWorkoutService(pool, trackedWorkoutRepository, workoutItemRepository, trackedWorkoutItemRepository, logger)
	trackedWorkoutItemService := service.NewTrackedWorkoutItemService(trackedWorkoutItemRepository, trackedWorkoutRepository, workoutItemRepository, logger)
	setService := service.NewSetService(setRepository, logger)
	exerciseService := service.NewExerciseService(exerciseRepository, logger)
	authService := service.NewAuthService(authRepository, userRepository, logger)
	userService := service.NewUserService(userRepository, logger)

	httproutes.RegisterRoutes(router, workoutService, workoutItemService, trackedWorkoutService, trackedWorkoutItemService, setService, exerciseService, authService, userService)
	return router
}

func performJSON(router *gin.Engine, method string, path string, body any, token string) *httptest.ResponseRecorder {
	var reqBody *bytes.Reader
	if body == nil {
		reqBody = bytes.NewReader(nil)
	} else {
		encoded, err := json.Marshal(body)
		if err != nil {
			panic(err)
		}
		reqBody = bytes.NewReader(encoded)
	}

	req := httptest.NewRequest(method, path, reqBody)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	return w
}

func cleanSmokeTables(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `TRUNCATE
		refresh_tokens,
		tracked_workout_items,
		tracked_workouts,
		workout_items,
		workouts,
		workout_sets,
		workout_sets_information,
		exercises,
		users
		RESTART IDENTITY CASCADE`)
	require.NoError(t, err)
}

func smokeObfuscatedID(id uint64) string {
	return fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(id))
}
