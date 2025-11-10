// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import "time"

// WorkoutItem represents an individual exercise within a workout template.
// Supports up to 3 exercises for supersets or compound movements.
type WorkoutItem struct {
	Id          uint64
	WorkoutId   uint64
	Exercise1Id uint64
	Exercise2Id *uint64
	Exercise3Id *uint64
	OrderIndex  uint8
	SetsId      uint64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}
