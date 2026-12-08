package handler_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/handler"
	"github.com/stretchr/testify/assert"
)

type stubAuthService struct{}

func (s *stubAuthService) Register(ctx context.Context, userCreate *domain.UserCreate) (*domain.UserCreateResponse, error) {
	return nil, &domain.ConflictError{Resource: "email", Message: "Email already registered"}
}

func (s *stubAuthService) Login(ctx context.Context, userLogin *domain.UserLogin) (*domain.TokenPairResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}

func (s *stubAuthService) Refresh(ctx context.Context, refreshToken string) (*domain.TokenPairResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}

func (s *stubAuthService) Logout(ctx context.Context, userId uint64) (*domain.LogoutResponse, error) {
	return nil, &domain.InternalServerError{Message: "not implemented"}
}

func TestAuthHandler_RegisterDuplicateEmailReturnsConflict(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := handler.NewAuthHandler(&stubAuthService{})

	req := httptest.NewRequest(http.MethodPost, "/v1/register", strings.NewReader(`{"email":"existing@example.com","password":"password123"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	h.Register(c)

	assert.Equal(t, http.StatusConflict, c.Writer.Status())
}
