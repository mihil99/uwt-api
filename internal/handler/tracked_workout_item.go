package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
)

// TrackedWorkoutItemHandler defines HTTP handlers for tracked workout items.
type TrackedWorkoutItemHandler interface {
	Create(c *gin.Context)
	GetById(c *gin.Context)
	List(c *gin.Context)
	ListByTrackedWorkoutId(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

type trackedWorkoutItemHandler struct {
	service domain.TrackedWorkoutItemService
}

// NewTrackedWorkoutItemHandler creates a tracked workout item handler.
func NewTrackedWorkoutItemHandler(service domain.TrackedWorkoutItemService) TrackedWorkoutItemHandler {
	return &trackedWorkoutItemHandler{service: service}
}

// Create handles adding a tracked item under a tracked workout.
func (h *trackedWorkoutItemHandler) Create(c *gin.Context) {
	var uri domain.TrackedWorkoutItemByTrackedWorkoutUri
	if !bindURI(c, &uri) {
		return
	}

	var req domain.TrackedWorkoutItemCreate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	response, err := h.service.Create(c.Request.Context(), uint64(uri.TrackedWorkoutId), &req)
	if err != nil {
		writeDomainError(c, err, "Failed to create tracked workout item")
		return
	}
	c.JSON(http.StatusCreated, response)
}

// GetById retrieves a tracked workout item by ID.
func (h *trackedWorkoutItemHandler) GetById(c *gin.Context) {
	var uri domain.TrackedWorkoutItemUri
	if !bindURI(c, &uri) {
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	response, err := h.service.GetById(c.Request.Context(), uint64(uri.Id))
	if err != nil {
		writeDomainError(c, err, "Failed to retrieve tracked workout item")
		return
	}
	c.JSON(http.StatusOK, response)
}

// List retrieves all tracked workout items owned by the current actor.
func (h *trackedWorkoutItemHandler) List(c *gin.Context) {
	limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	response, err := h.service.List(c.Request.Context(), limit, offset)
	if err != nil {
		writeDomainError(c, err, "Failed to retrieve tracked workout items")
		return
	}
	c.JSON(http.StatusOK, response)
}

// ListByTrackedWorkoutId retrieves items for one tracked workout.
func (h *trackedWorkoutItemHandler) ListByTrackedWorkoutId(c *gin.Context) {
	var uri domain.TrackedWorkoutItemByTrackedWorkoutUri
	if !bindURI(c, &uri) {
		return
	}
	limit, offset, ok := parsePagination(c)
	if !ok {
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	response, err := h.service.ListByTrackedWorkoutId(c.Request.Context(), uint64(uri.TrackedWorkoutId), limit, offset)
	if err != nil {
		writeDomainError(c, err, "Failed to retrieve tracked workout items")
		return
	}
	c.JSON(http.StatusOK, response)
}

// Update changes status and/or tracking information for a tracked item.
func (h *trackedWorkoutItemHandler) Update(c *gin.Context) {
	var uri domain.TrackedWorkoutItemUri
	if !bindURI(c, &uri) {
		return
	}

	var req domain.TrackedWorkoutItemUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	response, err := h.service.Update(c.Request.Context(), uint64(uri.Id), &req)
	if err != nil {
		writeDomainError(c, err, "Failed to update tracked workout item")
		return
	}
	c.JSON(http.StatusOK, response)
}

// Delete soft-deletes a tracked workout item.
func (h *trackedWorkoutItemHandler) Delete(c *gin.Context) {
	var uri domain.TrackedWorkoutItemUri
	if !bindURI(c, &uri) {
		return
	}
	if !bindAuthenticatedUser(c) {
		return
	}

	if err := h.service.Delete(c.Request.Context(), uint64(uri.Id)); err != nil {
		writeDomainError(c, err, "Failed to delete tracked workout item")
		return
	}
	c.Status(http.StatusNoContent)
}
