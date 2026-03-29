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

func TestWorkoutItemHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Creates workout item successfully with 201 status", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutItemService(t)
		h := handler.NewWorkoutItemHandler(mockService)

		mockService.EXPECT().
			Create(mock.Anything, uint64(10), mock.MatchedBy(func(req *domain.WorkoutItemCreate) bool {
				return req.Exercise1Id == domain.Id(100) &&
					req.OrderIndex == 1 &&
					req.SetsId == domain.Id(200)
			})).
			Return(&domain.WorkoutItemResponse{
				Id:          domain.Id(300),
				WorkoutId:   domain.Id(10),
				Exercise1Id: domain.Id(100),
				OrderIndex:  1,
				SetsId:      domain.Id(200),
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}, nil)

		req := httptest.NewRequest(
			http.MethodPost,
			"/v1/workouts/10/items",
			strings.NewReader(fmt.Sprintf(`{"exercise1Id":%s,"orderIndex":1,"setsId":%s}`, obfuscatedID(100), obfuscatedID(200))),
		)
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutId", Value: obfuscatedID(10)}}

		h.Create(c)
		assert.Equal(t, http.StatusCreated, c.Writer.Status())
	})

	t.Run("Returns 400 for invalid JSON", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutItemService(t)
		h := handler.NewWorkoutItemHandler(mockService)

		req := httptest.NewRequest(http.MethodPost, "/v1/workouts/10/items", strings.NewReader(`{"exercise1Id"`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutId", Value: obfuscatedID(10)}}

		h.Create(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})
}

func TestWorkoutItemHandler_GetById(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Returns workout item with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutItemService(t)
		h := handler.NewWorkoutItemHandler(mockService)

		mockService.EXPECT().
			GetById(mock.Anything, uint64(11)).
			Return(&domain.WorkoutItemResponse{
				Id:          domain.Id(11),
				WorkoutId:   domain.Id(10),
				Exercise1Id: domain.Id(100),
				OrderIndex:  1,
				SetsId:      domain.Id(200),
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/workout-items/11", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutItemId", Value: obfuscatedID(11)}}

		h.GetById(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})
}

func TestWorkoutItemHandler_ListByWorkoutId(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Returns list with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutItemService(t)
		h := handler.NewWorkoutItemHandler(mockService)

		mockService.EXPECT().
			ListByWorkoutId(mock.Anything, uint64(10), (*uint)(nil), (*uint)(nil)).
			Return([]domain.WorkoutItemResponse{
				{Id: domain.Id(1), WorkoutId: domain.Id(10), Exercise1Id: domain.Id(100), OrderIndex: 1, SetsId: domain.Id(200)},
				{Id: domain.Id(2), WorkoutId: domain.Id(10), Exercise1Id: domain.Id(101), OrderIndex: 2, SetsId: domain.Id(200)},
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/workouts/10/items", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutId", Value: obfuscatedID(10)}}

		h.ListByWorkoutId(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())

		var response []domain.WorkoutItemResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Len(t, response, 2)
	})
}

func TestWorkoutItemHandler_Update(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Updates workout item successfully with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutItemService(t)
		h := handler.NewWorkoutItemHandler(mockService)

		mockService.EXPECT().
			Update(mock.Anything, uint64(11), mock.MatchedBy(func(req *domain.WorkoutItemUpdate) bool {
				return req.OrderIndex != nil && *req.OrderIndex == 2
			})).
			Return(&domain.WorkoutItemResponse{
				Id:          domain.Id(11),
				WorkoutId:   domain.Id(10),
				Exercise1Id: domain.Id(100),
				OrderIndex:  2,
				SetsId:      domain.Id(200),
			}, nil)

		req := httptest.NewRequest(http.MethodPatch, "/v1/workout-items/11", strings.NewReader(`{"orderIndex":2}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutItemId", Value: obfuscatedID(11)}}

		h.Update(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})
}

func TestWorkoutItemHandler_Delete(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Deletes workout item successfully with 204 status", func(t *testing.T) {
		mockService := mocks.NewMockWorkoutItemService(t)
		h := handler.NewWorkoutItemHandler(mockService)

		mockService.EXPECT().
			Delete(mock.Anything, uint64(11)).
			Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/v1/workout-items/11", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Set("userId", uint64(42))
		c.Params = gin.Params{{Key: "workoutItemId", Value: obfuscatedID(11)}}

		h.Delete(c)
		assert.Equal(t, http.StatusNoContent, c.Writer.Status())
	})
}
