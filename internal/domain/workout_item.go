// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import "time"

// WorkoutItem represents an individual exercise within a workout template.
// Supports up to 3 exercises for supersets or compound movements.
type WorkoutItem struct {
	Id          uint64     `db:"id"`
	WorkoutId   uint64     `db:"workout_id"`
	Exercise1Id uint64     `db:"exercise1_id"`
	Exercise2Id *uint64    `db:"exercise2_id"`
	Exercise3Id *uint64    `db:"exercise3_id"`
	OrderIndex  uint8      `db:"order_index"`
	SetsId      uint64     `db:"sets_id"`
	CreatedAt   time.Time  `db:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at"`
}
