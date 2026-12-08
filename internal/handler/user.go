package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
)

// UserHandler defines HTTP handlers for user profile endpoints.
type UserHandler interface {
	Create(c *gin.Context)
	GetById(c *gin.Context)
	List(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type userHandler struct {
	service domain.UserService
}

// NewUserHandler creates a user HTTP handler.
func NewUserHandler(service domain.UserService) UserHandler {
	return &userHandler{service: service}
}

// Create handles authenticated user creation requests.
func (h *userHandler) Create(c *gin.Context) {
	var req domain.UserCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	response, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		writeDomainError(c, err, "Failed to create user")
		return
	}
	c.JSON(http.StatusCreated, response)
}

// GetById returns a sanitized user profile.
func (h *userHandler) GetById(c *gin.Context) {
	var uri domain.UserUri
	if !bindURI(c, &uri) {
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	response, err := h.service.GetById(c.Request.Context(), uint64(uri.Id))
	if err != nil {
		writeDomainError(c, err, "Failed to retrieve user")
		return
	}
	c.JSON(http.StatusOK, response)
}

// List returns sanitized user profiles.
func (h *userHandler) List(c *gin.Context) {
	limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	response, err := h.service.List(c.Request.Context(), limit, offset)
	if err != nil {
		writeDomainError(c, err, "Failed to retrieve users")
		return
	}
	c.JSON(http.StatusOK, response)
}

// Update changes the authenticated user's own profile.
func (h *userHandler) Update(c *gin.Context) {
	var uri domain.UserUri
	if !bindURI(c, &uri) {
		return
	}

	var req domain.UserUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	response, err := h.service.Update(c.Request.Context(), uint64(uri.Id), &req)
	if err != nil {
		writeDomainError(c, err, "Failed to update user")
		return
	}
	c.JSON(http.StatusOK, response)
}

// Delete soft-deletes the authenticated user's own profile.
func (h *userHandler) Delete(c *gin.Context) {
	var uri domain.UserUri
	if !bindURI(c, &uri) {
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	if err := h.service.Delete(c.Request.Context(), uint64(uri.Id)); err != nil {
		writeDomainError(c, err, "Failed to delete user")
		return
	}
	c.Status(http.StatusNoContent)
}
