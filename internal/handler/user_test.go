package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/handler"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubUserService struct {
	called bool
}

func (s *stubUserService) Create(ctx context.Context, userCreate *domain.UserCreate) (*domain.UserResponse, error) {
	s.called = true
	userId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "missing user"}
	}
	email := userCreate.Email
	return &domain.UserResponse{Id: domain.Id(userId + 1), Email: &email, AuthType: domain.AuthTypeBasic}, nil
}

func (s *stubUserService) GetById(ctx context.Context, id uint64) (*domain.UserResponse, error) {
	s.called = true
	email := "user@example.com"
	return &domain.UserResponse{Id: domain.Id(id), Email: &email, AuthType: domain.AuthTypeBasic}, nil
}

func (s *stubUserService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.UserResponse, error) {
	s.called = true
	if _, ok := domain.UserIDFromContext(ctx); !ok {
		return nil, &domain.UnauthorizedError{Message: "missing user"}
	}
	email := "user@example.com"
	return []domain.UserResponse{{Id: domain.Id(42), Email: &email, AuthType: domain.AuthTypeBasic}}, nil
}

func (s *stubUserService) Update(ctx context.Context, id uint64, userUpdate *domain.UserUpdate) (*domain.UserResponse, error) {
	s.called = true
	if id != 42 {
		return nil, &domain.ForbiddenError{Message: "wrong user"}
	}
	email := "updated@example.com"
	return &domain.UserResponse{Id: domain.Id(id), Email: &email, AuthType: domain.AuthTypeBasic}, nil
}

func (s *stubUserService) Delete(ctx context.Context, id uint64) error {
	s.called = true
	return &domain.ForbiddenError{Message: "wrong user"}
}

func TestUserHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &stubUserService{}
	h := handler.NewUserHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/v1/users?limit=10&offset=0", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("userId", uint64(42))

	h.List(c)

	assert.Equal(t, http.StatusOK, c.Writer.Status())
	assert.True(t, service.called)

	var response []domain.UserResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	require.Len(t, response, 1)
	assert.Equal(t, domain.Id(42), response[0].Id)
}

func TestUserHandler_Update(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &stubUserService{}
	h := handler.NewUserHandler(service)

	req := httptest.NewRequest(http.MethodPatch, "/v1/users/42", strings.NewReader(`{"email":"updated@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("userId", uint64(42))
	c.Params = gin.Params{{Key: "userId", Value: obfuscatedID(42)}}

	h.Update(c)

	assert.Equal(t, http.StatusOK, c.Writer.Status())
	assert.True(t, service.called)
}

func TestUserHandler_MalformedPathIdDoesNotCallService(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &stubUserService{}
	h := handler.NewUserHandler(service)

	req := httptest.NewRequest(http.MethodGet, "/v1/users/999999999999999999999999999999999999", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("userId", uint64(42))
	c.Params = gin.Params{{Key: "userId", Value: "999999999999999999999999999999999999"}}

	h.GetById(c)

	assert.Equal(t, http.StatusBadRequest, c.Writer.Status())
	assert.False(t, service.called)
}

func TestUserHandler_DeleteMapsForbidden(t *testing.T) {
	gin.SetMode(gin.TestMode)
	service := &stubUserService{}
	h := handler.NewUserHandler(service)

	req := httptest.NewRequest(http.MethodDelete, "/v1/users/99", nil)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req
	c.Set("userId", uint64(42))
	c.Params = gin.Params{{Key: "userId", Value: obfuscatedID(99)}}

	h.Delete(c)

	assert.Equal(t, http.StatusForbidden, c.Writer.Status())
	assert.True(t, service.called)

	var response map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))
	_, ok := response["error"]
	assert.True(t, ok)
}
