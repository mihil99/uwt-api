// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import "time"

// Workout represents a workout template created by a user.
// Contains a collection of WorkoutItems defining the exercises and their order.
type Workout struct {
	Id        uint64     `db:"id"`
	UserId    uint64     `db:"user_id"`
	Title     string     `db:"title"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
	DeletedAt *time.Time `db:"deleted_at"`
}
