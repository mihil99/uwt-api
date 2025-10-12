package server

import (
	gin "github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/handler/http"
)

func Create() *gin.Engine {
	server := gin.Default()
	server.GET("/", func(c *gin.Context) {
		c.String(200, "Hi!\n")
	})
	http.RegisterRoutes(server)
	return server
}
