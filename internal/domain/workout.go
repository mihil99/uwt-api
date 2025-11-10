// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import "time"

// Workout represents a workout template created by a user.
// Contains a collection of WorkoutItems defining the exercises and their order.
type Workout struct {
	Id        uint64
	UserId    uint64
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}
