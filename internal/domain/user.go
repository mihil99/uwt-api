package domain

import "time"

type User struct {
	id        int
	createdAt time.Time
	updatedAt time.Time
}
