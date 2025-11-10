// Package handler provides HTTP request handlers for the API.
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
)

// ExerciseHandler defines the HTTP handler interface for exercise endpoints.
type ExerciseHandler interface {
	Create(c *gin.Context)
	GetById(c *gin.Context)
	List(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

// exerciseHandler is the Gin-based implementation of ExerciseHandler.
type exerciseHandler struct {
	service domain.ExerciseService
}

// NewExerciseHandler creates a new exercise HTTP handler.
func NewExerciseHandler(service domain.ExerciseService) ExerciseHandler {
	return &exerciseHandler{
		service: service,
	}
}

// Create handles exercise creation requests.
// Expects ExerciseCreate JSON in request body.
// Returns 201 Created with ExerciseCreateResponse on success.
// Returns 400 Bad Request if validation fails.
// Returns 500 Internal Server Error if creation fails.
func (h *exerciseHandler) Create(c *gin.Context) {
	var req domain.ExerciseCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	response, err := h.service.Create(c.Request.Context(), &req)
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create exercise"})
		return
	}
	c.JSON(http.StatusCreated, response)
}

// GetById handles requests to retrieve a single exercise by ID.
// Expects exerciseId URI parameter.
// Returns 200 OK with ExerciseResponse on success.
// Returns 400 Bad Request if URI parameter invalid.
// Returns 500 Internal Server Error if exercise not found.
func (h *exerciseHandler) GetById(c *gin.Context) {
	var uri domain.ExerciseUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.service.GetById(c.Request.Context(), uint64(uri.Id))
	if err != nil {
		var notFoundErr *domain.NotFoundError
		var internalErr *domain.InternalServerError

		if errors.As(err, &notFoundErr) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve exercise"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// List handles requests to retrieve a paginated list of exercises.
// Accepts optional limit and offset query parameters.
// Returns 200 OK with array of ExerciseResponse on success.
// Returns 400 Bad Request if query parameters invalid.
// Returns 500 Internal Server Error if retrieval fails.
func (h *exerciseHandler) List(c *gin.Context) {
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

	exercises, err := h.service.List(c.Request.Context(), limit, offset)
	if err != nil {
		var internalErr *domain.InternalServerError

		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve exercises"})
		return
	}
	c.JSON(http.StatusOK, exercises)
}

// Update handles exercise update requests.
// Expects exerciseId URI parameter and ExerciseUpdate JSON in request body.
// Returns 200 OK with ExerciseUpdateResponse on success.
// Returns 400 Bad Request if validation fails.
// Returns 500 Internal Server Error if update fails.
func (h *exerciseHandler) Update(c *gin.Context) {
	var uri domain.ExerciseUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req domain.ExerciseUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.service.Update(c.Request.Context(), uint64(uri.Id), &req)
	if err != nil {
		var notFoundErr *domain.NotFoundError
		var validationErr *domain.ValidationError
		var internalErr *domain.InternalServerError

		if errors.As(err, &notFoundErr) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update exercise"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// Delete handles exercise deletion requests (soft delete).
// Expects exerciseId URI parameter.
// Returns 204 No Content on success.
// Returns 400 Bad Request if URI parameter invalid.
// Returns 500 Internal Server Error if deletion fails.
func (h *exerciseHandler) Delete(c *gin.Context) {
	var uri domain.ExerciseUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.Delete(c.Request.Context(), uint64(uri.Id)); err != nil {
		var notFoundErr *domain.NotFoundError
		var internalErr *domain.InternalServerError

		if errors.As(err, &notFoundErr) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete exercise"})
		return
	}
	c.Status(http.StatusNoContent)
}
