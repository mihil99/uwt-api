package domain

import "fmt"

type NotFoundError struct {
	EntityType string
	Id         uint
}

func (e *NotFoundError) Error() error {
	return fmt.Errorf("%s with Id %d not found", e.EntityType, e.Id)
}

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() error {
	return fmt.Errorf("Validation failed on %s: %s", e.Field, e.Message)
}
