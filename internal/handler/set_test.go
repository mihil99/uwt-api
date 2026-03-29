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

func TestSetHandler_Create(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Creates set successfully with 201 status", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		mockService.EXPECT().
			Create(mock.Anything, mock.MatchedBy(func(req *domain.SetCreate) bool {
				return req.Type == domain.SetTypeStraight
			})).
			Return(&domain.SetResponse{
				Id:             domain.Id(123),
				Type:           domain.SetTypeStraight,
				SetInformation: json.RawMessage(`{"sets":[{"reps":8}]}`),
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}, nil)

		req := httptest.NewRequest(http.MethodPost, "/v1/sets", strings.NewReader(`{"setType":1,"setInformation":{"sets":[{"reps":8}]}}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.Create(c)
		assert.Equal(t, http.StatusCreated, c.Writer.Status())
	})

	t.Run("Returns 400 for invalid JSON", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		req := httptest.NewRequest(http.MethodPost, "/v1/sets", strings.NewReader(`{"setType":1`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.Create(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})

	t.Run("Returns 400 for validation error from service", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		mockService.EXPECT().
			Create(mock.Anything, mock.Anything).
			Return(nil, &domain.ValidationError{Field: "setInformation", Message: "invalid payload"})

		req := httptest.NewRequest(http.MethodPost, "/v1/sets", strings.NewReader(`{"setType":1,"setInformation":{}}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.Create(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})
}

func TestSetHandler_GetById(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Returns set with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		mockService.EXPECT().
			GetById(mock.Anything, uint64(123)).
			Return(&domain.SetResponse{
				Id:             domain.Id(123),
				Type:           domain.SetTypeStraight,
				SetInformation: json.RawMessage(`{"sets":[{"reps":8}]}`),
				CreatedAt:      time.Now(),
				UpdatedAt:      time.Now(),
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/sets/123", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{{Key: "setId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.GetById(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})

	t.Run("Returns 400 for invalid set ID", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		req := httptest.NewRequest(http.MethodGet, "/v1/sets/invalid", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{{Key: "setId", Value: "invalid"}}

		h.GetById(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})

	t.Run("Returns 404 for not found", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		mockService.EXPECT().
			GetById(mock.Anything, uint64(999)).
			Return(nil, &domain.NotFoundError{EntityType: domain.EntityTypeSet, Id: 999})

		req := httptest.NewRequest(http.MethodGet, "/v1/sets/999", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{{Key: "setId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(999))}}

		h.GetById(c)
		assert.Equal(t, http.StatusNotFound, c.Writer.Status())
	})
}

func TestSetHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Returns list of sets with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		mockService.EXPECT().
			List(mock.Anything, (*uint)(nil), (*uint)(nil)).
			Return([]domain.SetResponse{
				{Id: domain.Id(1), Type: domain.SetTypeStraight},
				{Id: domain.Id(2), Type: domain.SetTypeDrop},
			}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/sets", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.List(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())

		var response []domain.SetResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		assert.Len(t, response, 2)
	})

	t.Run("Passes limit and offset query parameters to service", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		limit := uint(10)
		offset := uint(5)

		mockService.EXPECT().
			List(mock.Anything, &limit, &offset).
			Return([]domain.SetResponse{}, nil)

		req := httptest.NewRequest(http.MethodGet, "/v1/sets?limit=10&offset=5", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.List(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})

	t.Run("Returns 400 for invalid pagination parameters", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		req := httptest.NewRequest(http.MethodGet, "/v1/sets?limit=bad", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req

		h.List(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})
}

func TestSetHandler_Update(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Updates set successfully with 200 status", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		mockService.EXPECT().
			Update(mock.Anything, uint64(123), mock.MatchedBy(func(req *domain.SetUpdate) bool {
				return req.Type == domain.SetTypeDrop
			})).
			Return(&domain.SetResponse{
				Id:             domain.Id(123),
				Type:           domain.SetTypeDrop,
				SetInformation: json.RawMessage(`{"initial":{"reps":8},"drops":[{"reps":6}]}`),
				CreatedAt:      time.Now().Add(-time.Hour),
				UpdatedAt:      time.Now(),
			}, nil)

		req := httptest.NewRequest(http.MethodPatch, "/v1/sets/123", strings.NewReader(`{"setType":2,"setInformation":{"initial":{"reps":8},"drops":[{"reps":6}]}}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{{Key: "setId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.Update(c)
		assert.Equal(t, http.StatusOK, c.Writer.Status())
	})

	t.Run("Returns 400 for invalid set ID", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		req := httptest.NewRequest(http.MethodPatch, "/v1/sets/invalid", strings.NewReader(`{"setType":1,"setInformation":{"sets":[{"reps":8}]}}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{{Key: "setId", Value: "invalid"}}

		h.Update(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})

	t.Run("Returns 400 for invalid JSON", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		req := httptest.NewRequest(http.MethodPatch, "/v1/sets/123", strings.NewReader(`{"setType":1`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{{Key: "setId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.Update(c)
		assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	})

	t.Run("Returns 404 for not found", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		mockService.EXPECT().
			Update(mock.Anything, uint64(999), mock.Anything).
			Return(nil, &domain.NotFoundError{EntityType: domain.EntityTypeSet, Id: 999})

		req := httptest.NewRequest(http.MethodPatch, "/v1/sets/999", strings.NewReader(`{"setType":1,"setInformation":{"sets":[{"reps":8}]}}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{{Key: "setId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(999))}}

		h.Update(c)
		assert.Equal(t, http.StatusNotFound, c.Writer.Status())
	})
}

func TestSetHandler_Delete(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("Deletes set successfully with 204 status", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		mockService.EXPECT().
			Delete(mock.Anything, uint64(123)).
			Return(nil)

		req := httptest.NewRequest(http.MethodDelete, "/v1/sets/123", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{{Key: "setId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(123))}}

		h.Delete(c)
		assert.Equal(t, http.StatusNoContent, c.Writer.Status())
	})

	t.Run("Returns 404 for not found", func(t *testing.T) {
		mockService := mocks.NewMockSetService(t)
		h := handler.NewSetHandler(mockService)

		mockService.EXPECT().
			Delete(mock.Anything, uint64(999)).
			Return(&domain.NotFoundError{EntityType: domain.EntityTypeSet, Id: 999})

		req := httptest.NewRequest(http.MethodDelete, "/v1/sets/999", nil)
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = req
		c.Params = gin.Params{{Key: "setId", Value: fmt.Sprintf("%d", obfuscation.GetObfuscator().Obfuscate(999))}}

		h.Delete(c)
		assert.Equal(t, http.StatusNotFound, c.Writer.Status())
	})
}
