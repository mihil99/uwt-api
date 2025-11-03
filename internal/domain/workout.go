package domain

import "time"

type Workout struct {
	Id        uint64
	UserId    uint64
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}
