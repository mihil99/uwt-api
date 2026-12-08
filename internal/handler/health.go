// Package handler provides HTTP request handlers for the API.
package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// HealthHandler defines the HTTP handler interface for health check endpoints.
type HealthHandler interface {
	Ping(c *gin.Context)
	Check(c *gin.Context)
}

// healthHandler is the Gin-based implementation of HealthHandler.
type healthHandler struct {
	startedAt time.Time
}

// NewHealthHandler creates a new health check HTTP handler.
func NewHealthHandler() HealthHandler {
	return &healthHandler{startedAt: time.Now().UTC()}
}

// Ping handles simple ping requests for basic service availability.
// Returns 200 OK with status message.
func (h *healthHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

// Check handles health check requests for service status.
// Returns 200 OK with status message.
func (h *healthHandler) Check(c *gin.Context) {
	now := time.Now().UTC()
	c.JSON(http.StatusOK, gin.H{
		"status":        "ok",
		"checkedAt":     now.Format(time.RFC3339),
		"uptimeSeconds": int64(now.Sub(h.startedAt).Seconds()),
	})
}
