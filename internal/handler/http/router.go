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
		router.GET("/ping", handlerStub)
		router.GET("/health-check", handlerStub)

		workouts := v1.Group("/workouts")
		{
			workouts.GET("/", handlerStub)
			workouts.POST("/", handlerStub)

			specificWorkout := workouts.Group("/:id")
			{
				specificWorkout.GET("/", handlerStub)
				specificWorkout.PATCH("/", handlerStub)
				specificWorkout.PUT("/", handlerStub)

				specificWorkoutItems := specificWorkout.Group("/workout-items")
				{
					specificWorkoutItems.GET("/", handlerStub)
					specificWorkoutItems.PATCH("/", handlerStub)
					specificWorkoutItems.PUT("/", handlerStub)

					specificWorkoutItem := specificWorkoutItems.Group("/:id")
					{
						specificWorkoutItem.GET("/", handlerStub)
						specificWorkoutItem.PATCH("/", handlerStub)
						specificWorkoutItem.PUT("/", handlerStub)

						specificWorkoutItemSets := specificWorkoutItem.Group("/sets")
						{
							specificWorkoutItemSets.GET("/", handlerStub)
							specificWorkoutItemSets.PATCH("/", handlerStub)
							specificWorkoutItemSets.PUT("/", handlerStub)

							specificWorkoutItemSet := specificWorkoutItemSets.Group("/:id")
							{
								specificWorkoutItemSet.GET("/", handlerStub)
								specificWorkoutItemSet.PATCH("/", handlerStub)
								specificWorkoutItemSet.PUT("/", handlerStub)
							}
						}
					}
				}
			}

		}

		exercises := v1.Group("/exercises", handlerStub)
		{
			exercises.GET("/", handlerStub)
			exercises.POST("/", handlerStub)

			specificExercise := exercises.Group("/:id")
			{
				specificExercise.GET("/", handlerStub)
				specificExercise.PATCH("/", handlerStub)
				specificExercise.PUT("/", handlerStub)
			}
		}

		users := v1.Group("/users")
		{
			users.GET("/", handlerStub)
			users.POST("/", handlerStub)

			specificUser := users.Group("/:id")
			{
				specificUser.GET("/", handlerStub)
				specificUser.PUT("/", handlerStub)
				specificUser.PATCH("/", handlerStub)
			}
		}

		v1.POST("/login", handlerStub)
		v1.POST("/logout", handlerStub)
		v1.POST("/refresh", handlerStub)
	}
}
