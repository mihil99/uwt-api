package http_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
	httproutes "github.com/mihil99/uwt-api/internal/handler/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type noopWorkoutService struct{}

func (s *noopWorkoutService) Create(ctx context.Context, workout *domain.WorkoutCreate) (*domain.WorkoutResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopWorkoutService) GetById(ctx context.Context, id uint64) (*domain.WorkoutResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopWorkoutService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.WorkoutResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopWorkoutService) Update(ctx context.Context, id uint64, workout *domain.WorkoutUpdate) (*domain.WorkoutResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopWorkoutService) Delete(ctx context.Context, id uint64) error {
	return &domain.InternalServerError{Message: "not implemented"}
}

type noopExerciseService struct{}

func (s *noopExerciseService) Create(ctx context.Context, exercise *domain.ExerciseCreate) (*domain.ExerciseResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopExerciseService) GetById(ctx context.Context, id uint64) (*domain.ExerciseResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopExerciseService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.ExerciseResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopExerciseService) Update(ctx context.Context, id uint64, exercise *domain.ExerciseUpdate) (*domain.ExerciseResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopExerciseService) Delete(ctx context.Context, id uint64) error {
	return &domain.InternalServerError{Message: "not implemented"}
}

type noopWorkoutItemService struct{}

func (s *noopWorkoutItemService) Create(ctx context.Context, workoutId uint64, workoutItem *domain.WorkoutItemCreate) (*domain.WorkoutItemResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopWorkoutItemService) GetById(ctx context.Context, id uint64) (*domain.WorkoutItemResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopWorkoutItemService) ListByWorkoutId(ctx context.Context, workoutId uint64, limit *uint, offset *uint) ([]domain.WorkoutItemResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopWorkoutItemService) Update(ctx context.Context, id uint64, workoutItem *domain.WorkoutItemUpdate) (*domain.WorkoutItemResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopWorkoutItemService) Delete(ctx context.Context, id uint64) error {
	return &domain.InternalServerError{Message: "not implemented"}
}

type noopTrackedWorkoutService struct{}

func (s *noopTrackedWorkoutService) Create(ctx context.Context, trackedWorkout *domain.TrackedWorkoutCreate) (*domain.TrackedWorkoutCreateResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopTrackedWorkoutService) GetById(ctx context.Context, id uint64) (*domain.TrackedWorkoutResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopTrackedWorkoutService) List(ctx context.Context, status *domain.TrackingStatus, limit *uint, offset *uint) ([]domain.TrackedWorkoutResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopTrackedWorkoutService) Update(ctx context.Context, id uint64, trackedWorkout *domain.TrackedWorkoutUpdate) (*domain.TrackedWorkoutUpdateResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopTrackedWorkoutService) Delete(ctx context.Context, id uint64) error {
	return &domain.InternalServerError{Message: "not implemented"}
}

type noopSetService struct{}

func (s *noopSetService) Create(ctx context.Context, set *domain.SetCreate) (*domain.SetResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopSetService) FindOrCreate(ctx context.Context, set *domain.SetCreate) (*domain.SetResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopSetService) GetById(ctx context.Context, id uint64) (*domain.SetResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopSetService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.SetResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopSetService) Update(ctx context.Context, id uint64, set *domain.SetUpdate) (*domain.SetResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopSetService) Delete(ctx context.Context, id uint64) error {
	return &domain.InternalServerError{Message: "not implemented"}
}

type noopAuthService struct{}

func (s *noopAuthService) Register(ctx context.Context, userCreate *domain.UserCreate) (*domain.UserCreateResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopAuthService) Login(ctx context.Context, userLogin *domain.UserLogin) (*domain.TokenPairResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopAuthService) Refresh(ctx context.Context, refreshToken string) (*domain.TokenPairResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}
func (s *noopAuthService) Logout(ctx context.Context, userId uint64) (*domain.LogoutResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}

func hasRoute(routes []gin.RouteInfo, method string, path string) bool {
	for _, route := range routes {
		if route.Method == method && route.Path == path {
			return true
		}
	}
	return false
}

func TestRegisterRoutes_WorkoutRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	httproutes.RegisterRoutes(router, &noopWorkoutService{}, &noopWorkoutItemService{}, &noopTrackedWorkoutService{}, &noopSetService{}, &noopExerciseService{}, &noopAuthService{})

	routes := router.Routes()
	assert.True(t, hasRoute(routes, http.MethodGet, "/v1/workouts"))
	assert.True(t, hasRoute(routes, http.MethodPost, "/v1/workouts"))
	assert.True(t, hasRoute(routes, http.MethodGet, "/v1/workouts/:workoutId"))
	assert.True(t, hasRoute(routes, http.MethodPatch, "/v1/workouts/:workoutId"))
	assert.True(t, hasRoute(routes, http.MethodPut, "/v1/workouts/:workoutId"))
	assert.True(t, hasRoute(routes, http.MethodDelete, "/v1/workouts/:workoutId"))
}

func TestRegisterRoutes_WorkoutRoutesProtectedByAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	httproutes.RegisterRoutes(router, &noopWorkoutService{}, &noopWorkoutItemService{}, &noopTrackedWorkoutService{}, &noopSetService{}, &noopExerciseService{}, &noopAuthService{})

	tests := []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/v1/workouts"},
		{method: http.MethodPost, path: "/v1/workouts", body: `{"title":"A"}`},
		{method: http.MethodGet, path: "/v1/workouts/1"},
		{method: http.MethodPatch, path: "/v1/workouts/1", body: `{"title":"A"}`},
		{method: http.MethodPut, path: "/v1/workouts/1", body: `{"title":"A"}`},
		{method: http.MethodDelete, path: "/v1/workouts/1"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, http.NoBody)
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			require.NotEqual(t, http.StatusNotFound, w.Code, "route should be registered")
			assert.Equal(t, http.StatusUnauthorized, w.Code, "workout route should require auth")
		})
	}
}

func TestRegisterRoutes_SetRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	httproutes.RegisterRoutes(router, &noopWorkoutService{}, &noopWorkoutItemService{}, &noopTrackedWorkoutService{}, &noopSetService{}, &noopExerciseService{}, &noopAuthService{})

	routes := router.Routes()
	assert.True(t, hasRoute(routes, http.MethodGet, "/v1/sets"))
	assert.True(t, hasRoute(routes, http.MethodPost, "/v1/sets"))
	assert.True(t, hasRoute(routes, http.MethodGet, "/v1/sets/:setId"))
	assert.True(t, hasRoute(routes, http.MethodPatch, "/v1/sets/:setId"))
	assert.True(t, hasRoute(routes, http.MethodPut, "/v1/sets/:setId"))
	assert.True(t, hasRoute(routes, http.MethodDelete, "/v1/sets/:setId"))
}

func TestRegisterRoutes_WorkoutItemRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	httproutes.RegisterRoutes(router, &noopWorkoutService{}, &noopWorkoutItemService{}, &noopTrackedWorkoutService{}, &noopSetService{}, &noopExerciseService{}, &noopAuthService{})

	routes := router.Routes()
	assert.True(t, hasRoute(routes, http.MethodGet, "/v1/workouts/:workoutId/items"))
	assert.True(t, hasRoute(routes, http.MethodPost, "/v1/workouts/:workoutId/items"))
	assert.True(t, hasRoute(routes, http.MethodGet, "/v1/workout-items/:workoutItemId"))
	assert.True(t, hasRoute(routes, http.MethodPatch, "/v1/workout-items/:workoutItemId"))
	assert.True(t, hasRoute(routes, http.MethodPut, "/v1/workout-items/:workoutItemId"))
	assert.True(t, hasRoute(routes, http.MethodDelete, "/v1/workout-items/:workoutItemId"))
}

func TestRegisterRoutes_WorkoutItemRoutesProtectedByAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	httproutes.RegisterRoutes(router, &noopWorkoutService{}, &noopWorkoutItemService{}, &noopTrackedWorkoutService{}, &noopSetService{}, &noopExerciseService{}, &noopAuthService{})

	tests := []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/v1/workouts/1/items"},
		{method: http.MethodPost, path: "/v1/workouts/1/items", body: `{"exercise1Id":1,"orderIndex":1,"setsId":1}`},
		{method: http.MethodGet, path: "/v1/workout-items/1"},
		{method: http.MethodPatch, path: "/v1/workout-items/1", body: `{"orderIndex":2}`},
		{method: http.MethodPut, path: "/v1/workout-items/1", body: `{"orderIndex":2}`},
		{method: http.MethodDelete, path: "/v1/workout-items/1"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, http.NoBody)
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			require.NotEqual(t, http.StatusNotFound, w.Code, "route should be registered")
			assert.Equal(t, http.StatusUnauthorized, w.Code, "workout item route should require auth")
		})
	}
}

func TestRegisterRoutes_TrackedWorkoutRoutesRegistered(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	httproutes.RegisterRoutes(router, &noopWorkoutService{}, &noopWorkoutItemService{}, &noopTrackedWorkoutService{}, &noopSetService{}, &noopExerciseService{}, &noopAuthService{})

	routes := router.Routes()
	assert.True(t, hasRoute(routes, http.MethodGet, "/v1/tracked-workouts"))
	assert.True(t, hasRoute(routes, http.MethodPost, "/v1/tracked-workouts"))
	assert.True(t, hasRoute(routes, http.MethodGet, "/v1/tracked-workouts/:trackedWorkoutId"))
	assert.True(t, hasRoute(routes, http.MethodPatch, "/v1/tracked-workouts/:trackedWorkoutId"))
	assert.True(t, hasRoute(routes, http.MethodPut, "/v1/tracked-workouts/:trackedWorkoutId"))
	assert.True(t, hasRoute(routes, http.MethodDelete, "/v1/tracked-workouts/:trackedWorkoutId"))
}

func TestRegisterRoutes_TrackedWorkoutRoutesProtectedByAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	httproutes.RegisterRoutes(router, &noopWorkoutService{}, &noopWorkoutItemService{}, &noopTrackedWorkoutService{}, &noopSetService{}, &noopExerciseService{}, &noopAuthService{})

	tests := []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/v1/tracked-workouts"},
		{method: http.MethodPost, path: "/v1/tracked-workouts", body: `{"workoutId":1}`},
		{method: http.MethodGet, path: "/v1/tracked-workouts/1"},
		{method: http.MethodPatch, path: "/v1/tracked-workouts/1", body: `{"status":"DONE"}`},
		{method: http.MethodPut, path: "/v1/tracked-workouts/1", body: `{"status":"DONE"}`},
		{method: http.MethodDelete, path: "/v1/tracked-workouts/1"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, http.NoBody)
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			require.NotEqual(t, http.StatusNotFound, w.Code, "route should be registered")
			assert.Equal(t, http.StatusUnauthorized, w.Code, "tracked workout route should require auth")
		})
	}
}
