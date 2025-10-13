package http

import (
	gin "github.com/gin-gonic/gin"
)

func RegisterRoutes(router *gin.Engine) {
	handlerStub := func(c *gin.Context) {
		c.String(200, "[%s] %s\n", c.Request.Method, c.Request.URL.Path)
	}

	// general
	router.GET("/ping", handlerStub)
	router.GET("/health-check", handlerStub)

	v1 := router.Group("/v1")
	{
		// workouts
		workouts := v1.Group("/workouts")
		{
			// general
			workouts.GET("", handlerStub)
			workouts.POST("", handlerStub)

			// specific
			workouts.GET("/:workoutId", handlerStub)
			workouts.PATCH("/:workoutId", handlerStub)
			workouts.PUT("/:workoutId", handlerStub)
			workouts.DELETE("/:workoutId", handlerStub)
		}

		// workout items
		specificWorkoutItems := v1.Group("/workouts/:workoutId/items")
		{
			// general
			specificWorkoutItems.GET("", handlerStub)
			specificWorkoutItems.POST("", handlerStub)
			specificWorkoutItems.PUT("", handlerStub)

			// specific
			specificWorkoutItems.GET("/:workoutItemId", handlerStub)
			specificWorkoutItems.PATCH("/:workoutItemId", handlerStub)
			specificWorkoutItems.PUT("/:workoutItemId", handlerStub)
			specificWorkoutItems.DELETE("/:workoutItemId", handlerStub)
		}

		// sets
		sets := v1.Group("/workouts/:workoutId/items/:workoutItemId/sets")
		{
			// general
			sets.GET("", handlerStub)
			sets.POST("", handlerStub)
			sets.PUT("", handlerStub)

			// specific
			sets.GET("/:setId", handlerStub)
			sets.PATCH("/:setId", handlerStub)
			sets.PUT("/:setId", handlerStub)
			sets.DELETE("/:setId", handlerStub)
		}

		// exercises
		exercises := v1.Group("/exercises", handlerStub)
		{
			// general
			exercises.GET("", handlerStub)
			exercises.POST("", handlerStub)
			exercises.PUT("", handlerStub)

			// specific
			exercises.GET("/:exerciseId", handlerStub)
			exercises.PATCH("/:exerciseId", handlerStub)
			exercises.PUT("/:exerciseId", handlerStub)
			exercises.DELETE("/:exerciseId", handlerStub)
		}

		// users
		users := v1.Group("/users")
		{
			// general
			users.GET("", handlerStub)
			users.POST("", handlerStub)

			// specific
			users.GET("/:userId", handlerStub)
			users.PUT("/:userId", handlerStub)
			users.PATCH("/:userId", handlerStub)
		}

		// auth
		v1.POST("/login", handlerStub)
		v1.POST("/logout", handlerStub)
		v1.POST("/refresh", handlerStub)

	}

}
