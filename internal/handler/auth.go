package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
)

// TODO: Add rate limiting

// AuthHandler defines the HTTP handler interface for authentication endpoints.
type AuthHandler interface {
	Register(c *gin.Context)
	Login(c *gin.Context)
	Refresh(c *gin.Context)
	Logout(c *gin.Context)
}

// authHandler is the Gin-based implementation of AuthHandler.
type authHandler struct {
	service domain.AuthService
}

// NewAuthHandler creates a new authentication HTTP handler.
func NewAuthHandler(service domain.AuthService) AuthHandler {
	return &authHandler{
		service: service,
	}
}

// Register handles user registration requests.
// Expects UserCreate JSON in request body.
// Returns 201 Created with UserCreateResponse on success.
// Returns 400 Bad Request if validation fails.
// Returns 500 Internal Server Error if registration fails.
func (h *authHandler) Register(c *gin.Context) {
	var req domain.UserCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	response, err := h.service.Register(c.Request.Context(), &req)
	if err != nil {
		var validationErr *domain.ValidationError
		var internalErr *domain.InternalServerError

		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Registration failed"})
		return
	}
	c.JSON(http.StatusCreated, response)
}

// Login handles user authentication requests.
// Expects UserLogin JSON in request body.
// Returns 200 OK with TokenPairResponse on success.
// Returns 400 Bad Request if validation fails.
// Returns 401 Unauthorized if credentials are invalid.
func (h *authHandler) Login(c *gin.Context) {
	var req domain.UserLogin
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	response, err := h.service.Login(c.Request.Context(), &req)
	if err != nil {
		var unauthorizedErr *domain.UnauthorizedError
		var internalErr *domain.InternalServerError

		if errors.As(err, &unauthorizedErr) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Login failed"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// Refresh handles token refresh requests.
// Expects UserRefresh JSON in request body with refresh token.
// Returns 200 OK with new TokenPairResponse on success.
// Returns 400 Bad Request if validation fails.
// Returns 500 Internal Server Error if refresh fails.
func (h *authHandler) Refresh(c *gin.Context) {
	var req domain.UserRefresh
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	response, err := h.service.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		var unauthorizedErr *domain.UnauthorizedError
		var internalErr *domain.InternalServerError

		if errors.As(err, &unauthorizedErr) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Token refresh failed"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// Logout handles user logout requests.
// Expects userId in Gin context (set by authentication middleware).
// Invalidates all refresh tokens for the user.
// Returns 200 OK with AuthResponse on success.
// Returns 500 Internal Server Error if logout fails.
func (h *authHandler) Logout(c *gin.Context) {
	userId := c.GetUint64("userId")
	response, err := h.service.Logout(c.Request.Context(), userId)
	if err != nil {
		var internalErr *domain.InternalServerError

		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Logout failed"})
		return
	}
	c.JSON(http.StatusOK, response)
}
