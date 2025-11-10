package domain

import "fmt"

const (
	EntityTypeUser     = "User"
	EntityTypeExercise = "Exercise"
)

type NotFoundError struct {
	EntityType string
	Id         uint64
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("%s with Id %d not found", e.EntityType, e.Id)
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("Validation failed on %s: %s", e.Field, e.Message)
}

type UnauthorizedError struct {
	Message string
}

func (e *UnauthorizedError) Error() string {
	return fmt.Sprintf("Unauthorized: %s", e.Message)
}
