package domain

import "time"

type BaseImage struct {
	Id        uint64
	Url       string
	Hash      string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type UserImage struct {
	BaseImage
	UserId uint64
}

type ExerciseImage struct {
	BaseImage
	ExerciseId uint64
	OrderIndex uint8
}

type WorkoutImage struct {
	BaseImage
	WorkoutId  uint64
	OrderIndex uint8
}
