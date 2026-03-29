// Package http provides HTTP routing and handler registration for the API.
package http

import (
	gin "github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/handler"
	"github.com/mihil99/uwt-api/internal/middleware"
)

// RegisterRoutes sets up all HTTP routes for the application.
// Configures v1 API routes for workouts, exercises, users, and authentication.
func RegisterRoutes(router *gin.Engine, exerciseService *domain.ExerciseService, authService *domain.AuthService) {
	handlerStub := func(c *gin.Context) {
		c.String(200, "[%s] %s", c.Request.Method, c.Request.URL.Path)
	}
	exerciseHandler := handler.NewExerciseHandler(*exerciseService)
	authHandler := handler.NewAuthHandler(*authService)
	healthHandler := handler.NewHealthHandler()

	// general
	router.GET("/ping", healthHandler.Ping)
	router.GET("/health-check", healthHandler.Check)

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
		exercises := v1.Group("/exercises")
		{
			// general
			exercises.GET("", exerciseHandler.List)

			// specific
			exercises.GET("/:exerciseId", exerciseHandler.GetById)

			securedExercises := exercises.Group("/")
			securedExercises.Use(middleware.AuthMiddleware())
			{
				securedExercises.POST("", exerciseHandler.Create)
				securedExercises.PATCH("/:exerciseId", exerciseHandler.Update)
				securedExercises.PUT("/:exerciseId", exerciseHandler.Update)
				securedExercises.DELETE("/:exerciseId", exerciseHandler.Delete)
			}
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
		auth := v1.Group("/")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/logout", middleware.AuthMiddleware(), authHandler.Logout)
			auth.POST("/refresh", authHandler.Refresh)
		}

	}

}
