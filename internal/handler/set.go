// Package handler provides HTTP request handlers for the API.
package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
)

// SetHandler defines the HTTP handler interface for set endpoints.
type SetHandler interface {
	Create(c *gin.Context)
	GetById(c *gin.Context)
	List(c *gin.Context)
	Update(c *gin.Context)
	Delete(c *gin.Context)
}

// setHandler is the Gin-based implementation of SetHandler.
type setHandler struct {
	service domain.SetService
}

// NewSetHandler creates a new set HTTP handler.
func NewSetHandler(service domain.SetService) SetHandler {
	return &setHandler{
		service: service,
	}
}

// Create handles set creation requests.
func (h *setHandler) Create(c *gin.Context) {
	var req domain.SetCreate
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create set"})
		return
	}
	c.JSON(http.StatusCreated, response)
}

// GetById handles requests to retrieve a single set by ID.
func (h *setHandler) GetById(c *gin.Context) {
	var uri domain.SetUri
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve set"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// List handles requests to retrieve a paginated list of sets.
func (h *setHandler) List(c *gin.Context) {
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

	sets, err := h.service.List(c.Request.Context(), limit, offset)
	if err != nil {
		var internalErr *domain.InternalServerError
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve sets"})
		return
	}
	c.JSON(http.StatusOK, sets)
}

// Update handles set update requests (copy-on-write).
func (h *setHandler) Update(c *gin.Context) {
	var uri domain.SetUri
	if err := c.ShouldBindUri(&uri); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var req domain.SetUpdate
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.service.Update(c.Request.Context(), uint64(uri.Id), &req)
	if err != nil {
		var validationErr *domain.ValidationError
		var notFoundErr *domain.NotFoundError
		var internalErr *domain.InternalServerError

		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &notFoundErr) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.As(err, &internalErr) {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update set"})
		return
	}
	c.JSON(http.StatusOK, response)
}

// Delete handles set deletion requests (soft delete).
func (h *setHandler) Delete(c *gin.Context) {
	var uri domain.SetUri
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
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete set"})
		return
	}
	c.Status(http.StatusNoContent)
}
