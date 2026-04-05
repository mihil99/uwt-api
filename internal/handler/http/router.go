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
// Configures v1 API routes for workouts, sets, exercises, users, and authentication.
func RegisterRoutes(
	router *gin.Engine,
	workoutService domain.WorkoutService,
	workoutItemService domain.WorkoutItemService,
	trackedWorkoutService domain.TrackedWorkoutService,
	setService domain.SetService,
	exerciseService domain.ExerciseService,
	authService domain.AuthService,
) {
	handlerStub := func(c *gin.Context) {
		c.String(200, "[%s] %s", c.Request.Method, c.Request.URL.Path)
	}
	workoutHandler := handler.NewWorkoutHandler(workoutService)
	workoutItemHandler := handler.NewWorkoutItemHandler(workoutItemService)
	trackedWorkoutHandler := handler.NewTrackedWorkoutHandler(trackedWorkoutService)
	setHandler := handler.NewSetHandler(setService)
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
		specificWorkoutItems.Use(authMiddleware)
		{
			specificWorkoutItems.GET("", workoutItemHandler.ListByWorkoutId)
			specificWorkoutItems.POST("", workoutItemHandler.Create)
		}

		workoutItems := v1.Group("/workout-items")
		workoutItems.Use(authMiddleware)
		{
			workoutItems.GET("/:workoutItemId", workoutItemHandler.GetById)
			workoutItems.PATCH("/:workoutItemId", workoutItemHandler.Update)
			workoutItems.PUT("/:workoutItemId", workoutItemHandler.Update)
			workoutItems.DELETE("/:workoutItemId", workoutItemHandler.Delete)
		}

		// tracked workouts
		trackedWorkouts := v1.Group("/tracked-workouts")
		trackedWorkouts.Use(authMiddleware)
		{
			trackedWorkouts.GET("", trackedWorkoutHandler.List)
			trackedWorkouts.POST("", trackedWorkoutHandler.Create)
			trackedWorkouts.GET("/:trackedWorkoutId", trackedWorkoutHandler.GetById)
			trackedWorkouts.PATCH("/:trackedWorkoutId", trackedWorkoutHandler.Update)
			trackedWorkouts.PUT("/:trackedWorkoutId", trackedWorkoutHandler.Update)
			trackedWorkouts.DELETE("/:trackedWorkoutId", trackedWorkoutHandler.Delete)
		}

		// sets
		sets := v1.Group("/sets")
		{
			sets.GET("", setHandler.List)
			sets.POST("", setHandler.Create)
			sets.GET("/:setId", setHandler.GetById)
			sets.PATCH("/:setId", setHandler.Update)
			sets.PUT("/:setId", setHandler.Update)
			sets.DELETE("/:setId", setHandler.Delete)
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
