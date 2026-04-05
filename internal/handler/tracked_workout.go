// Package handler provides HTTP request handlers for the API.
package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
)

// TrackedWorkoutHandler defines the HTTP handler interface for tracked workout endpoints.
type TrackedWorkoutHandler interface {
	Create(c *gin.Context)
	GetById(c *gin.Context)
	List(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

// trackedWorkoutHandler is the Gin-based implementation of TrackedWorkoutHandler.
type trackedWorkoutHandler struct {
	service domain.TrackedWorkoutService
}

// NewTrackedWorkoutHandler creates a new tracked workout HTTP handler.
func NewTrackedWorkoutHandler(service domain.TrackedWorkoutService) TrackedWorkoutHandler {
	return &trackedWorkoutHandler{
		service: service,
	}
}

// Create handles tracked workout start requests.
func (h *trackedWorkoutHandler) Create(c *gin.Context) {
	var req domain.TrackedWorkoutCreate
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create tracked workout"})
		return
	}

	c.JSON(http.StatusCreated, response)
}

// GetById handles requests to retrieve a tracked workout by ID.
func (h *trackedWorkoutHandler) GetById(c *gin.Context) {
	var uri domain.TrackedWorkoutUri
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tracked workout"})
		return
	}

	c.JSON(http.StatusOK, response)
}

// List handles requests to retrieve tracked workouts for the current actor.
func (h *trackedWorkoutHandler) List(c *gin.Context) {
	limitParam := c.Query("limit")
	offsetParam := c.Query("offset")
	statusParam := c.Query("status")

	var limit *uint
	var offset *uint
	var status *domain.TrackingStatus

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

	if statusParam != "" {
		parsedStatus, err := parseTrackingStatus(statusParam)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid status parameter"})
			return
		}
		status = &parsedStatus
	}

	userId, err := getContextUserId(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}
	ctx := domain.ContextWithUserID(c.Request.Context(), userId)
	c.Request = c.Request.WithContext(ctx)

	response, err := h.service.List(c.Request.Context(), status, limit, offset)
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve tracked workouts"})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Update handles tracked workout update requests.
func (h *trackedWorkoutHandler) Update(c *gin.Context) {
	var uri domain.TrackedWorkoutUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req domain.TrackedWorkoutUpdate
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update tracked workout"})
		return
	}

	c.JSON(http.StatusOK, response)
}

// Delete handles tracked workout deletion requests (soft delete).
func (h *trackedWorkoutHandler) Delete(c *gin.Context) {
	var uri domain.TrackedWorkoutUri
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete tracked workout"})
		return
	}

	c.Status(http.StatusNoContent)
}

func parseTrackingStatus(raw string) (domain.TrackingStatus, error) {
	var status domain.TrackingStatus
	if err := status.Scan(strings.ToUpper(strings.TrimSpace(raw))); err != nil {
		return domain.TrackingStatusUnknown, err
	}
	return status, nil
}
