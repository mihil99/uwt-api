// Package http provides HTTP routing and handler registration for the API.
package http

import (
	"time"

	gin "github.com/gin-gonic/gin"
	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/handler"
	"github.com/mihil99/uwt-api/internal/middleware"
)

// RegisterRoutes sets up all HTTP routes for the application.
// Configures v1 API routes for workouts, exercises, users, and authentication.
func RegisterRoutes(router *gin.Engine, workoutService domain.WorkoutService, exerciseService domain.ExerciseService, authService domain.AuthService) {
	handlerStub := func(c *gin.Context) {
		c.String(200, "[%s] %s", c.Request.Method, c.Request.URL.Path)
	}
	workoutHandler := handler.NewWorkoutHandler(workoutService)
	exerciseHandler := handler.NewExerciseHandler(exerciseService)
	authHandler := handler.NewAuthHandler(authService)
	healthHandler := handler.NewHealthHandler()
	authRateLimiter := middleware.NewRateLimitMiddleware(10, time.Minute)
	authMiddleware := middleware.AuthMiddleware()

	// general
	router.GET("/ping", healthHandler.Ping)
	router.GET("/health-check", healthHandler.Check)

	v1 := router.Group("/v1")
	{
		// workouts
		workouts := v1.Group("/workouts")
		workouts.Use(authMiddleware)
		{
			workouts.GET("", workoutHandler.List)
			workouts.POST("", workoutHandler.Create)
			workouts.GET("/:workoutId", workoutHandler.GetById)
			workouts.PATCH("/:workoutId", workoutHandler.Update)
			workouts.PUT("/:workoutId", workoutHandler.Update)
			workouts.DELETE("/:workoutId", workoutHandler.Delete)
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

		// exercises (public)
		exercisesPublic := v1.Group("/exercises")
		{
			// general
			exercisesPublic.GET("", exerciseHandler.List)

			// specific
			exercisesPublic.GET("/:exerciseId", exerciseHandler.GetById)
		}

		// exercises (authenticated)
		exercisesPrivate := v1.Group("/exercises")
		exercisesPrivate.Use(authMiddleware)
		{
			exercisesPrivate.POST("", exerciseHandler.Create)
			exercisesPrivate.PATCH("/:exerciseId", exerciseHandler.Update)
			exercisesPrivate.PUT("/:exerciseId", exerciseHandler.Update)
			exercisesPrivate.DELETE("/:exerciseId", exerciseHandler.Delete)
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

		// auth (public)
		authPublic := v1.Group("/")
		{
			authPublic.POST("/refresh", authHandler.Refresh)
		}

		// auth (public + rate limited)
		authPublicRateLimited := v1.Group("/")
		authPublicRateLimited.Use(authRateLimiter)
		{
			authPublicRateLimited.POST("/register", authHandler.Register)
			authPublicRateLimited.POST("/login", authHandler.Login)
		}

		// auth (authenticated)
		authPrivate := v1.Group("/")
		authPrivate.Use(authMiddleware)
		{
			authPrivate.POST("/logout", authHandler.Logout)
		}

	}

}
