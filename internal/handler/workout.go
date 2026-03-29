// Package handler provides HTTP request handlers for the API.
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
)

// WorkoutHandler defines the HTTP handler interface for workout endpoints.
type WorkoutHandler interface {
	Create(c *gin.Context)
	GetById(c *gin.Context)
	List(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

// workoutHandler is the Gin-based implementation of WorkoutHandler.
type workoutHandler struct {
	service domain.WorkoutService
}

// NewWorkoutHandler creates a new workout HTTP handler.
func NewWorkoutHandler(service domain.WorkoutService) WorkoutHandler {
	return &workoutHandler{
		service: service,
	}
}

// Create handles workout creation requests.
// Expects WorkoutCreate JSON in request body.
// Returns 201 Created with WorkoutResponse on success.
func (h *workoutHandler) Create(c *gin.Context) {
	var req domain.WorkoutCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId, err := getContextUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	ctx := domain.ContextWithUserID(c.Request.Context(), userId)
	c.Request = c.Request.WithContext(ctx)

	response, err := h.service.Create(c.Request.Context(), &req)
	if err != nil {
		var validationErr *domain.ValidationError
		var unauthorizedErr *domain.UnauthorizedError
		var internalErr *domain.InternalServerError

		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &unauthorizedErr) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workout"})
		return
	}
	c.JSON(http.StatusCreated, response)
}

// GetById handles requests to retrieve a single workout by ID.
func (h *workoutHandler) GetById(c *gin.Context) {
	var uri domain.WorkoutUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId, err := getContextUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	ctx := domain.ContextWithUserID(c.Request.Context(), userId)
	c.Request = c.Request.WithContext(ctx)

	response, err := h.service.GetById(c.Request.Context(), uint64(uri.Id))
	if err != nil {
		var notFoundErr *domain.NotFoundError
		var forbiddenErr *domain.ForbiddenError
		var unauthorizedErr *domain.UnauthorizedError
		var internalErr *domain.InternalServerError

		if errors.As(err, &notFoundErr) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &forbiddenErr) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &unauthorizedErr) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve workout"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// List handles requests to retrieve a paginated list of workouts.
func (h *workoutHandler) List(c *gin.Context) {
	limitParam := c.Query("limit")
	offsetParam := c.Query("offset")

	var limit, offset *uint

	if limitParam != "" {
		limitValue, err := strconv.ParseUint(limitParam, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid limit parameter"})
			return
		}
		limitUint := uint(limitValue)
		limit = &limitUint
	}

	if offsetParam != "" {
		offsetValue, err := strconv.ParseUint(offsetParam, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid offset parameter"})
			return
		}
		offsetUint := uint(offsetValue)
		offset = &offsetUint
	}

	userId, err := getContextUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	ctx := domain.ContextWithUserID(c.Request.Context(), userId)
	c.Request = c.Request.WithContext(ctx)

	workouts, err := h.service.List(c.Request.Context(), limit, offset)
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve workouts"})
		return
	}
	c.JSON(http.StatusOK, workouts)
}

// Update handles workout update requests.
func (h *workoutHandler) Update(c *gin.Context) {
	var uri domain.WorkoutUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req domain.WorkoutUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId, err := getContextUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	ctx := domain.ContextWithUserID(c.Request.Context(), userId)
	c.Request = c.Request.WithContext(ctx)

	response, err := h.service.Update(c.Request.Context(), uint64(uri.Id), &req)
	if err != nil {
		var notFoundErr *domain.NotFoundError
		var validationErr *domain.ValidationError
		var forbiddenErr *domain.ForbiddenError
		var unauthorizedErr *domain.UnauthorizedError
		var internalErr *domain.InternalServerError

		if errors.As(err, &notFoundErr) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &forbiddenErr) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &unauthorizedErr) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update workout"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// Delete handles workout deletion requests (soft delete).
func (h *workoutHandler) Delete(c *gin.Context) {
	var uri domain.WorkoutUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId, err := getContextUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	ctx := domain.ContextWithUserID(c.Request.Context(), userId)
	c.Request = c.Request.WithContext(ctx)

	if err := h.service.Delete(c.Request.Context(), uint64(uri.Id)); err != nil {
		var notFoundErr *domain.NotFoundError
		var forbiddenErr *domain.ForbiddenError
		var unauthorizedErr *domain.UnauthorizedError
		var internalErr *domain.InternalServerError

		if errors.As(err, &notFoundErr) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &forbiddenErr) {
			c.JSON(http.StatusForbidden, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &unauthorizedErr) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workout"})
		return
	}
	c.Status(http.StatusNoContent)
}
