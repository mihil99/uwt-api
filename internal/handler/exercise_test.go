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
	"github.com/mihil99/uwt-api/internal/helpers"
	"github.com/mihil99/uwt-api/internal/mocks"
	"github.com/mihil99/uwt-api/internal/platform/obfuscation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestExerciseHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Creates exercise successfully with 201 status", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(req *domain.ExerciseCreate) bool {
				return req.Title == "Bench Press" && req.IsPublic == true
			})).
			Return(&domain.ExerciseCreateResponse{
				Id:        domain.Id(123),
				Title:     "Bench Press",
				IsPublic:  true,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil)

		requestBody := `{"title":"Bench Press","is_public":true}`
		req := httptest.NewRequest(http.MethodPost, "/v1/exercises", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.Create(c)

		assert.Equal(t, http.StatusCreated, c.Writer.Status())

		var response domain.ExerciseCreateResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.Id(123), response.Id)
		assert.Equal(t, "Bench Press", response.Title)
		assert.Equal(t, true, response.IsPublic)
	})

	t.Run("Returns 400 for invalid JSON", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		requestBody := `{"title":"Bench Press","is_public"tru`
		req := httptest.NewRequest(http.MethodPost, "/v1/exercises", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.Create(c)

		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 400 for missing required title field", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		requestBody := `{"is_public":true}`
		req := httptest.NewRequest(http.MethodPost, "/v1/exercises", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.Create(c)

		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 400 for ValidationError from service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Create(mock.Anything, mock.Anything).
			Return(nil, &domain.ValidationError{Field: "title", Message: "Title is required"})

		requestBody := `{"title":"   ","is_public":false}`
		req := httptest.NewRequest(http.MethodPost, "/v1/exercises", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.Create(c)

		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 500 for InternalServerError from service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Create(mock.Anything, mock.Anything).
			Return(nil, &domain.InternalServerError{Message: "Failed to create exercise"})

		requestBody := `{"title":"Test","is_public":false}`
		req := httptest.NewRequest(http.MethodPost, "/v1/exercises", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.Create(c)

		assert.Equal(t, http.StatusInternalServerError, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})
}

func TestExerciseHandler_GetById(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Returns exercise with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			GetById(mock.Anything, uint64(123)).
			Return(&domain.ExerciseResponse{
				Id:        domain.Id(123),
				Title:     "Squats",
				IsPublic:  true,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/exercises/123", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.GetById(c)

		assert.Equal(t, http.StatusOK, c.Writer.Status())

		var response domain.ExerciseResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.Id(123), response.Id)
		assert.Equal(t, "Squats", response.Title)
	})

	t.Run("Returns 400 for invalid exercise ID format", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		req := httptest.NewRequest(http.MethodGet, "/v1/exercises/invalid", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: "invalid"}}

		h.GetById(c)

		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 404 for NotFoundError from service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			GetById(mock.Anything, uint64(999)).
			Return(nil, &domain.NotFoundError{EntityType: domain.EntityTypeExercise, Id: 999})

		req := httptest.NewRequest(http.MethodGet, "/v1/exercises/999", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{
			Key:   "exerciseId",
			Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(999)),
		}}

		h.GetById(c)

		assert.Equal(t, http.StatusNotFound, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 500 for InternalServerError from service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			GetById(mock.Anything, uint64(123)).
			Return(nil, &domain.InternalServerError{Message: "Failed to retrieve exercise"})

		req := httptest.NewRequest(http.MethodGet, "/v1/exercises/123", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.GetById(c)

		assert.Equal(t, http.StatusInternalServerError, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})
}

func TestExerciseHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Returns list of exercises with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			List(mock.Anything, (*uint)(nil), (*uint)(nil)).
			Return([]domain.ExerciseResponse{
				{Id: domain.Id(1), Title: "Exercise 1", IsPublic: true},
				{Id: domain.Id(2), Title: "Exercise 2", IsPublic: false},
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/exercises", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.List(c)

		assert.Equal(t, http.StatusOK, c.Writer.Status())

		var response []domain.ExerciseResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response, 2)
		assert.Equal(t, "Exercise 1", response[0].Title)
		assert.Equal(t, "Exercise 2", response[1].Title)
	})

	t.Run("Returns empty list with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			List(mock.Anything, (*uint)(nil), (*uint)(nil)).
			Return([]domain.ExerciseResponse{}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/exercises", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.List(c)

		assert.Equal(t, http.StatusOK, c.Writer.Status())

		var response []domain.ExerciseResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Len(t, response, 0)
	})

	t.Run("Passes limit and offset query parameters to service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		limit := uint(10)
		offset := uint(5)

		mockService.EXPECT().
			List(mock.Anything, &limit, &offset).
			Return([]domain.ExerciseResponse{}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/exercises?limit=10&offset=5", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.List(c)

		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})

	t.Run("Returns 400 for invalid limit parameter", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		req := httptest.NewRequest(http.MethodGet, "/v1/exercises?limit=invalid", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.List(c)

		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 400 for invalid offset parameter", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		req := httptest.NewRequest(http.MethodGet, "/v1/exercises?offset=invalid", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.List(c)

		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 500 for InternalServerError from service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			List(mock.Anything, mock.Anything, mock.Anything).
			Return(nil, &domain.InternalServerError{Message: "Failed to retrieve exercises"})

		req := httptest.NewRequest(http.MethodGet, "/v1/exercises", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.List(c)

		assert.Equal(t, http.StatusInternalServerError, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})
}

func TestExerciseHandler_Update(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Updates exercise successfully with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Update(mock.Anything, uint64(123), mock.MatchedBy(func(req *domain.ExerciseUpdate) bool {
				return req.Title != nil && *req.Title == "Updated Title"
			})).
			Return(&domain.ExerciseUpdateResponse{
				Id:        domain.Id(123),
				Title:     "Updated Title",
				IsPublic:  true,
				CreatedAt: time.Now().Add(-24 * time.Hour),
				UpdatedAt: time.Now(),
			}, nil)

		requestBody := `{"title":"Updated Title"}`
		req := httptest.NewRequest(http.MethodPatch, "/v1/exercises/123", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.Update(c)

		assert.Equal(t, http.StatusOK, c.Writer.Status())

		var response domain.ExerciseUpdateResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, domain.Id(123), response.Id)
		assert.Equal(t, "Updated Title", response.Title)
	})

	t.Run("Returns 400 for invalid exercise ID", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		requestBody := `{"title":"Updated Title"}`
		req := httptest.NewRequest(http.MethodPatch, "/v1/exercises/invalid", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: "invalid"}}

		h.Update(c)

		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 400 for invalid JSON", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		requestBody := `{"title":"Updated Title"`
		req := httptest.NewRequest(http.MethodPatch, "/v1/exercises/123", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.Update(c)

		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 400 for ValidationError from service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Update(mock.Anything, uint64(123), mock.Anything).
			Return(nil, &domain.ValidationError{Field: "title", Message: "Title cannot be empty"})

		requestBody := `{"title":"   "}`
		req := httptest.NewRequest(http.MethodPatch, "/v1/exercises/123", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.Update(c)

		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 404 for NotFoundError from service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Update(mock.Anything, uint64(999), mock.Anything).
			Return(nil, &domain.NotFoundError{EntityType: domain.EntityTypeExercise, Id: 999})

		requestBody := `{"title":"Updated"}`
		req := httptest.NewRequest(http.MethodPatch, "/v1/exercises/999", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(999))}}

		h.Update(c)

		assert.Equal(t, http.StatusNotFound, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 500 for InternalServerError from service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Update(mock.Anything, uint64(123), mock.Anything).
			Return(nil, &domain.InternalServerError{Message: "Failed to update exercise"})

		requestBody := `{"title":"Updated"}`
		req := httptest.NewRequest(http.MethodPatch, "/v1/exercises/123", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.Update(c)

		assert.Equal(t, http.StatusInternalServerError, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Updates only provided fields", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Update(mock.Anything, uint64(123), mock.MatchedBy(func(req *domain.ExerciseUpdate) bool {
				return req.Title == nil &&
					req.Description != nil &&
					*req.Description == "New description"
			})).
			Return(&domain.ExerciseUpdateResponse{
				Id:          domain.Id(123),
				Title:       "Original Title",
				Description: helpers.StrPtr("New description"),
				IsPublic:    true,
				CreatedAt:   time.Now(),
				UpdatedAt:   time.Now(),
			}, nil)

		requestBody := `{"description":"New description"}`
		req := httptest.NewRequest(http.MethodPatch, "/v1/exercises/123", strings.NewReader(requestBody))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.Update(c)

		assert.Equal(t, http.StatusOK, c.Writer.Status())

		var response domain.ExerciseUpdateResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		assert.NoError(t, err)
		assert.Equal(t, "Original Title", response.Title)
		assert.Equal(t, "New description", *response.Description)
	})
}

func TestExerciseHandler_Delete(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Deletes exercise successfully with 204 status", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Delete(mock.Anything, uint64(123)).
			Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/v1/exercises/123", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.Delete(c)

		assert.Equal(t, http.StatusNoContent, c.Writer.Status())
		assert.Empty(t, w.Body.String())
	})

	t.Run("Returns 400 for invalid exercise ID", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		req := httptest.NewRequest(http.MethodDelete, "/v1/exercises/invalid", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: "invalid"}}

		h.Delete(c)

		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 404 for NotFoundError from service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Delete(mock.Anything, uint64(999)).
			Return(&domain.NotFoundError{EntityType: domain.EntityTypeExercise, Id: 999})

		req := httptest.NewRequest(http.MethodDelete, "/v1/exercises/999", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(999))}}

		h.Delete(c)

		assert.Equal(t, http.StatusNotFound, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})

	t.Run("Returns 500 for InternalServerError from service", func(t *testing.T) {
		mockService := mocks.NewMockExerciseService(t)
		h := handler.NewExerciseHandler(mockService)

		mockService.EXPECT().
			Delete(mock.Anything, uint64(123)).
			Return(&domain.InternalServerError{Message: "Failed to delete exercise"})

		req := httptest.NewRequest(http.MethodDelete, "/v1/exercises/123", nil)
		w := httptest.NewRecorder()

		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{gin.Param{Key: "exerciseId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.Delete(c)

		assert.Equal(t, http.StatusInternalServerError, c.Writer.Status())

		var response map[string]any
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Contains(t, response, "error")
	})
}
