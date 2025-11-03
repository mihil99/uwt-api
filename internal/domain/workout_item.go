package domain

import "time"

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
