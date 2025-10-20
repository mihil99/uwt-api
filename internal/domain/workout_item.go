package domain

type WorkoutItem struct {
	Id          uint
	WorkoutId   uint
	Exercise1Id uint
	Exercise2Id *uint
	Exercise3Id *uint
	OrderIndex  uint8
	SetsId      uint
	TimeTracking
}
