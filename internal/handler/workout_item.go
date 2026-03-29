// Package handler provides HTTP request handlers for the API.
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
)

// WorkoutItemHandler defines the HTTP handler interface for workout item endpoints.
type WorkoutItemHandler interface {
	Create(c *gin.Context)
	GetById(c *gin.Context)
	ListByWorkoutId(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

// workoutItemHandler is the Gin-based implementation of WorkoutItemHandler.
type workoutItemHandler struct {
	service domain.WorkoutItemService
}

// NewWorkoutItemHandler creates a new workout item HTTP handler.
func NewWorkoutItemHandler(service domain.WorkoutItemService) WorkoutItemHandler {
	return &workoutItemHandler{
		service: service,
	}
}

// Create handles workout item creation under a specific workout.
func (h *workoutItemHandler) Create(c *gin.Context) {
	var uri domain.WorkoutItemByWorkoutUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req domain.WorkoutItemCreate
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

	response, err := h.service.Create(c.Request.Context(), uint64(uri.WorkoutId), &req)
	if err != nil {
		var validationErr *domain.ValidationError
		var notFoundErr *domain.NotFoundError
		var forbiddenErr *domain.ForbiddenError
		var unauthorizedErr *domain.UnauthorizedError
		var internalErr *domain.InternalServerError

		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create workout item"})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetById handles retrieving a workout item by ID.
func (h *workoutItemHandler) GetById(c *gin.Context) {
	var uri domain.WorkoutItemUri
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve workout item"})
		return
	}

	c.JSON(http.StatusOK, response)
}

// ListByWorkoutId handles listing workout items for a workout.
func (h *workoutItemHandler) ListByWorkoutId(c *gin.Context) {
	var uri domain.WorkoutItemByWorkoutUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	limitParam := c.Query("limit")
	offsetParam := c.Query("offset")
	var limit *uint
	var offset *uint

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

	response, err := h.service.ListByWorkoutId(c.Request.Context(), uint64(uri.WorkoutId), limit, offset)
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve workout items"})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Update handles workout item update requests.
func (h *workoutItemHandler) Update(c *gin.Context) {
	var uri domain.WorkoutItemUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req domain.WorkoutItemUpdate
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
		var validationErr *domain.ValidationError
		var notFoundErr *domain.NotFoundError
		var forbiddenErr *domain.ForbiddenError
		var unauthorizedErr *domain.UnauthorizedError
		var internalErr *domain.InternalServerError

		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update workout item"})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Delete handles workout item deletion requests.
func (h *workoutItemHandler) Delete(c *gin.Context) {
	var uri domain.WorkoutItemUri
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete workout item"})
		return
	}

	c.Status(http.StatusNoContent)
}
