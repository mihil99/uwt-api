package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthHandler interface {
	Ping(c *gin.Context)
	Check(c *gin.Context)
}

type healthHandler struct {
}

func NewHealthHandler() HealthHandler {
	return &healthHandler{}
}

func (h *healthHandler) Ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func (h *healthHandler) Check(c *gin.Context) {
	// TODO: implement real health check
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
