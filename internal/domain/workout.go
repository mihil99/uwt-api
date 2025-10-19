package domain

import "time"

type Workout struct {
	id        int
	UserId    int
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

