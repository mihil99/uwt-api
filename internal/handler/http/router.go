package http

import (
	gin "github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	handlerStub := func(c *gin.Context) {
		c.String(200, "[%s] %s\n", c.Request.Method, c.Request.URL.Path)
	}

	router.GET("/ping", handlerStub)
	router.GET("/health-check", handlerStub)
	v1 := router.Group("/v1")
	{
		workout := v1.Group("/workout")
		{
			workout.GET("/", handlerStub)
			workout.POST("/", handlerStub)
			workout.PATCH("/", handlerStub)
		}
	}
}
