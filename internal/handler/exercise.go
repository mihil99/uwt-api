// Package handler provides HTTP request handlers for the API.
package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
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

func getContextUserId(c *gin.Context) (uint64, error) {
	userId, exists := c.Get("userId")
	if !exists {
		return 0, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	typedUserId, ok := userId.(uint64)
	if !ok {
		return 0, &domain.UnauthorizedError{Message: "Invalid authenticated user context"}
	}
	return typedUserId, nil
}

// Create handles exercise creation requests.
// Expects ExerciseCreate JSON in request body.
// Returns 201 Created with ExerciseResponse on success.
// Returns 400 Bad Request if validation fails.
// Returns 401 Unauthorized when user context is missing or invalid.
// Returns 500 Internal Server Error if creation fails.
func (h *exerciseHandler) Create(c *gin.Context) {
	var req domain.ExerciseCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userId, err := getContextUserId(c)
	if err == nil {
		ctx := domain.ContextWithUserID(c.Request.Context(), userId)
		c.Request = c.Request.WithContext(ctx)
	} else {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create exercise"})
		return
	}
	c.JSON(http.StatusCreated, response)
}

// GetById handles requests to retrieve a single exercise by ID.
// Expects exerciseId URI parameter.
// Returns 200 OK with ExerciseResponse on success.
// Returns 400 Bad Request if URI parameter invalid.
// Returns 404 Not Found if the exercise does not exist.
// Returns 500 Internal Server Error for unexpected failures.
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

	filters, hasFilters, err := parseExerciseListFilters(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var exercises []domain.ExerciseResponse
	if hasFilters {
		exercises, err = h.service.Search(c.Request.Context(), filters, limit, offset)
	} else {
		exercises, err = h.service.List(c.Request.Context(), limit, offset)
	}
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

func parseExerciseListFilters(c *gin.Context) (*domain.ExerciseListFilters, bool, error) {
	filters := &domain.ExerciseListFilters{}
	hasFilters := false

	if raw := strings.TrimSpace(c.Query("body_part")); raw != "" {
		bodyPart, err := domain.ParseBodyPart(raw)
		if err != nil {
			return nil, false, &domain.ValidationError{Field: "body_part", Message: "Invalid body_part parameter"}
		}
		filters.BodyPart = &bodyPart
		hasFilters = true
	}
	if raw := strings.TrimSpace(c.Query("exercise_type")); raw != "" {
		exerciseType, err := domain.ParseExerciseType(raw)
		if err != nil {
			return nil, false, &domain.ValidationError{Field: "exercise_type", Message: "Invalid exercise_type parameter"}
		}
		filters.ExerciseType = &exerciseType
		hasFilters = true
	}
	if raw := strings.TrimSpace(c.Query("equipment")); raw != "" {
		equipment, err := domain.ParseEquipment(raw)
		if err != nil {
			return nil, false, &domain.ValidationError{Field: "equipment", Message: "Invalid equipment parameter"}
		}
		filters.Equipment = &equipment
		hasFilters = true
	}
	if raw := strings.TrimSpace(c.Query("search")); raw != "" {
		filters.Search = &raw
		hasFilters = true
	}

	return filters, hasFilters, nil
}

// Update handles exercise update requests.
// Expects exerciseId URI parameter and ExerciseUpdate JSON in request body.
// Returns 200 OK with ExerciseResponse on success.
// Returns 400 Bad Request if validation fails.
// Returns 401 Unauthorized when user context is missing or invalid.
// Returns 403 Forbidden when attempting to update another user's exercise.
// Returns 404 Not Found if the exercise does not exist.
// Returns 500 Internal Server Error for unexpected failures.
func (h *exerciseHandler) Update(c *gin.Context) {
	var uri domain.ExerciseUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req domain.ExerciseUpdate
	if err := c.ShouldBindBodyWith(&req, binding.JSON); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	var raw map[string]any
	if err := c.ShouldBindBodyWith(&raw, binding.JSON); err == nil {
		_, req.DescriptionSet = raw["description"]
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update exercise"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// Delete handles exercise deletion requests (soft delete).
// Expects exerciseId URI parameter.
// Returns 204 No Content on success.
// Returns 400 Bad Request if URI parameter invalid.
// Returns 401 Unauthorized when user context is missing or invalid.
// Returns 403 Forbidden when attempting to delete another user's exercise.
// Returns 404 Not Found if the exercise does not exist.
// Returns 500 Internal Server Error for unexpected failures.
func (h *exerciseHandler) Delete(c *gin.Context) {
	var uri domain.ExerciseUri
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete exercise"})
		return
	}
	c.Status(http.StatusNoContent)
}
