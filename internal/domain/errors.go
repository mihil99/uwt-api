// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import "fmt"

// Entity type constants for error messages.
const (
	EntityTypeUser               = "User"
	EntityTypeExercise           = "Exercise"
	EntityTypeWorkout            = "Workout"
	EntityTypeWorkoutItem        = "WorkoutItem"
	EntityTypeTrackedWorkout     = "TrackedWorkout"
	EntityTypeTrackedWorkoutItem = "TrackedWorkoutItem"
	EntityTypeSet                = "Set"
)

// NotFoundError represents an error when an entity is not found.
type NotFoundError struct {
	EntityType string
	Id         uint64
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s with Id %d not found", e.EntityType, e.Id)
}

// ValidationError represents a validation failure on a specific field.
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("Validation failed on %s: %s", e.Field, e.Message)
}

// ConflictError represents a request that conflicts with existing state.
type ConflictError struct {
	Resource string
	Message  string
}

func (e *ConflictError) Error() string {
	if e.Resource == "" {
		return fmt.Sprintf("Conflict: %s", e.Message)
	}
	return fmt.Sprintf("Conflict on %s: %s", e.Resource, e.Message)
}

// UnauthorizedError represents an authentication or authorization failure.
type UnauthorizedError struct {
	Message string
}

func (e *UnauthorizedError) Error() string {
	return fmt.Sprintf("Unauthorized: %s", e.Message)
}

// ForbiddenError represents an authenticated request that lacks permissions.
type ForbiddenError struct {
	Message string
}

func (e *ForbiddenError) Error() string {
	return fmt.Sprintf("Forbidden: %s", e.Message)
}

// InternalServerError represents an unexpected server-side failure.
type InternalServerError struct {
	Message string
}

func (e *InternalServerError) Error() string {
	return fmt.Sprintf("Internal Server Error: %s", e.Message)
}
