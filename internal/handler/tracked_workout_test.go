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
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func trackedWorkoutIdPtr(id domain.Id) *domain.Id {
	return &id
}

func TestTrackedWorkoutHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Creates tracked workout successfully with 201 status", func(t *testing.T) {
		mockService := mocks.NewMockTrackedWorkoutService(t)
		h := handler.NewTrackedWorkoutHandler(mockService)

		mockService.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(req *domain.TrackedWorkoutCreate) bool {
				return req.WorkoutId != nil && *req.WorkoutId == domain.Id(123)
			})).
			Return(&domain.TrackedWorkoutCreateResponse{
				Id:        domain.Id(456),
				WorkoutId: trackedWorkoutIdPtr(domain.Id(123)),
				UserId:    domain.Id(42),
				Status:    domain.TrackingStatusCurrent,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil)

		req := httptest.NewRequest(http.MethodPost, "/v1/tracked-workouts", strings.NewReader(fmt.Sprintf(`{"workoutId":%s}`, obfuscatedID(123))))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))

		h.Create(c)
		assert.Equal(t, http.StatusCreated, c.Writer.Status())

		var response domain.TrackedWorkoutCreateResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Equal(t, domain.Id(456), response.Id)
		assert.Equal(t, domain.TrackingStatusCurrent, response.Status)
	})

	t.Run("Returns 400 for invalid JSON", func(t *testing.T) {
		mockService := mocks.NewMockTrackedWorkoutService(t)
		h := handler.NewTrackedWorkoutHandler(mockService)

		req := httptest.NewRequest(http.MethodPost, "/v1/tracked-workouts", strings.NewReader(`{"workoutId":`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))

		h.Create(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})
}

func TestTrackedWorkoutHandler_GetById(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Returns tracked workout with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockTrackedWorkoutService(t)
		h := handler.NewTrackedWorkoutHandler(mockService)

		mockService.EXPECT().
			GetById(mock.Anything, uint64(123)).
			Return(&domain.TrackedWorkoutResponse{
				Id:        domain.Id(123),
				WorkoutId: trackedWorkoutIdPtr(domain.Id(77)),
				UserId:    domain.Id(42),
				Status:    domain.TrackingStatusCurrent,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/tracked-workouts/123", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "trackedWorkoutId", Value: obfuscatedID(123)}}

		h.GetById(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})
}

func TestTrackedWorkoutHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Returns list filtered by status with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockTrackedWorkoutService(t)
		h := handler.NewTrackedWorkoutHandler(mockService)

		mockService.EXPECT().
			List(
				mock.Anything,
				mock.MatchedBy(func(status *domain.TrackingStatus) bool {
					return status != nil && *status == domain.TrackingStatusDone
				}),
				mock.MatchedBy(func(limit *uint) bool {
					return limit != nil && *limit == uint(10)
				}),
				mock.MatchedBy(func(offset *uint) bool {
					return offset != nil && *offset == uint(20)
				}),
			).
			Return([]domain.TrackedWorkoutResponse{
				{
					Id:        domain.Id(1),
					WorkoutId: trackedWorkoutIdPtr(domain.Id(5)),
					UserId:    domain.Id(42),
					Status:    domain.TrackingStatusDone,
				},
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/tracked-workouts?status=done&limit=10&offset=20", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))

		h.List(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})

	t.Run("Returns 400 for invalid status parameter", func(t *testing.T) {
		mockService := mocks.NewMockTrackedWorkoutService(t)
		h := handler.NewTrackedWorkoutHandler(mockService)

		req := httptest.NewRequest(http.MethodGet, "/v1/tracked-workouts?status=invalid", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))

		h.List(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})
}

func TestTrackedWorkoutHandler_Update(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Updates tracked workout successfully with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockTrackedWorkoutService(t)
		h := handler.NewTrackedWorkoutHandler(mockService)

		mockService.EXPECT().
			Update(mock.Anything, uint64(123), mock.MatchedBy(func(req *domain.TrackedWorkoutUpdate) bool {
				return req.Status != nil && *req.Status == domain.TrackingStatusDone
			})).
			Return(&domain.TrackedWorkoutUpdateResponse{
				Id:        domain.Id(123),
				WorkoutId: trackedWorkoutIdPtr(domain.Id(77)),
				UserId:    domain.Id(42),
				Status:    domain.TrackingStatusDone,
				CreatedAt: time.Now().Add(-time.Hour),
				UpdatedAt: time.Now(),
			}, nil)

		req := httptest.NewRequest(http.MethodPatch, "/v1/tracked-workouts/123", strings.NewReader(`{"status":3}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "trackedWorkoutId", Value: obfuscatedID(123)}}

		h.Update(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})
}

func TestTrackedWorkoutHandler_Delete(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Deletes tracked workout successfully with 204 status", func(t *testing.T) {
		mockService := mocks.NewMockTrackedWorkoutService(t)
		h := handler.NewTrackedWorkoutHandler(mockService)

		mockService.EXPECT().
			Delete(mock.Anything, uint64(123)).
			Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/v1/tracked-workouts/123", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "trackedWorkoutId", Value: obfuscatedID(123)}}

		h.Delete(c)
		assert.Equal(t, http.StatusNoContent, c.Writer.Status())
	})
}
