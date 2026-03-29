package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/handler"
	"github.com/mihil99/uwt-api/internal/mocks"
	"github.com/mihil99/uwt-api/internal/platform/obfuscation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestWorkoutHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Creates workout successfully with 201 status", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		mockService.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(req *domain.WorkoutCreate) bool {
				return req.Title == "Push Day"
			})).
			Return(&domain.WorkoutResponse{
				Id:        domain.Id(123),
				UserId:    domain.Id(42),
				Title:     "Push Day",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil)

		req := httptest.NewRequest(http.MethodPost, "/v1/workouts", strings.NewReader(`{"title":"Push Day"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))

		h.Create(c)
		assert.Equal(t, http.StatusCreated, c.Writer.Status())

		var response domain.WorkoutResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, domain.Id(123), response.Id)
		assert.Equal(t, "Push Day", response.Title)
	})

	t.Run("Returns 400 for invalid JSON", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		req := httptest.NewRequest(http.MethodPost, "/v1/workouts", strings.NewReader(`{"title":"oops"`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))

		h.Create(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})

	t.Run("Returns 401 when user context missing", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		req := httptest.NewRequest(http.MethodPost, "/v1/workouts", strings.NewReader(`{"title":"Push Day"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.Create(c)
		assert.Equal(t, http.StatusUnauthorized, c.Writer.Status())
	})
}

func TestWorkoutHandler_GetById(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Returns workout with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		mockService.EXPECT().
			GetById(mock.Anything, uint64(123)).
			Return(&domain.WorkoutResponse{
				Id:        domain.Id(123),
				UserId:    domain.Id(42),
				Title:     "Pull Day",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/workouts/123", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutId", Value: obfuscatedID(123)}}

		h.GetById(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})

	t.Run("Returns 400 for invalid workout ID", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		req := httptest.NewRequest(http.MethodGet, "/v1/workouts/invalid", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutId", Value: "invalid"}}

		h.GetById(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})

	t.Run("Returns 404 for not found", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		mockService.EXPECT().
			GetById(mock.Anything, uint64(999)).
			Return(nil, &domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: 999})

		req := httptest.NewRequest(http.MethodGet, "/v1/workouts/999", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutId", Value: obfuscatedID(999)}}

		h.GetById(c)
		assert.Equal(t, http.StatusNotFound, c.Writer.Status())
	})
}

func TestWorkoutHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Returns list of workouts with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		mockService.EXPECT().
			List(mock.Anything, (*uint)(nil), (*uint)(nil)).
			Return([]domain.WorkoutResponse{
				{Id: domain.Id(1), UserId: domain.Id(42), Title: "A"},
				{Id: domain.Id(2), UserId: domain.Id(42), Title: "B"},
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/workouts", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))

		h.List(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())

		var response []domain.WorkoutResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Len(t, response, 2)
	})

	t.Run("Returns 400 for invalid pagination parameters", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		req := httptest.NewRequest(http.MethodGet, "/v1/workouts?limit=bad", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))

		h.List(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})
}

func TestWorkoutHandler_Update(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Updates workout successfully with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		mockService.EXPECT().
			Update(mock.Anything, uint64(123), mock.MatchedBy(func(req *domain.WorkoutUpdate) bool {
				return req.Title != nil && *req.Title == "Updated"
			})).
			Return(&domain.WorkoutResponse{
				Id:        domain.Id(123),
				UserId:    domain.Id(42),
				Title:     "Updated",
				CreatedAt: time.Now().Add(-time.Hour),
				UpdatedAt: time.Now(),
			}, nil)

		req := httptest.NewRequest(http.MethodPatch, "/v1/workouts/123", strings.NewReader(`{"title":"Updated"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutId", Value: obfuscatedID(123)}}

		h.Update(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})

	t.Run("Returns 400 for invalid JSON", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		req := httptest.NewRequest(http.MethodPatch, "/v1/workouts/123", strings.NewReader(`{"title":"Updated"`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutId", Value: obfuscatedID(123)}}

		h.Update(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})
}

func TestWorkoutHandler_Delete(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Deletes workout successfully with 204 status", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		mockService.EXPECT().
			Delete(mock.Anything, uint64(123)).
			Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/v1/workouts/123", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutId", Value: obfuscatedID(123)}}

		h.Delete(c)
		assert.Equal(t, http.StatusNoContent, c.Writer.Status())
	})

	t.Run("Returns 404 for not found", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutService(t)
		h := handler.NewWorkoutHandler(mockService)

		mockService.EXPECT().
			Delete(mock.Anything, uint64(999)).
			Return(&domain.NotFoundError{EntityType: domain.EntityTypeWorkout, Id: 999})

		req := httptest.NewRequest(http.MethodDelete, "/v1/workouts/999", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutId", Value: obfuscatedID(999)}}

		h.Delete(c)
		assert.Equal(t, http.StatusNotFound, c.Writer.Status())
	})
}

func obfuscatedID(id uint64) string {
	return fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(id))
}
