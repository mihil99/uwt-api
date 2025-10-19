package domain

import "time"

type WorkoutItem struct {
	Id          int
	WorkoutId   int
	Exercise1Id int
	Exercise2Id *int
	Exercise3Id *int
	OrderIndex  int8
	SetsId      int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
