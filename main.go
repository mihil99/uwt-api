package main

import (
	gin "github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.GET("/", func(c *gin.Context) {
		c.String(200, "Working!")
	})
	router.Run()
}
