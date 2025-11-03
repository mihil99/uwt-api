package domain

import (
	"encoding/json"
	"time"
)

type Set struct {
	Id             uint64
	Type           SetType
	SetInformation json.RawMessage
	Hash           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}
