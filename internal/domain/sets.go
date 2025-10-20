package domain

import (
	"encoding/json"
	"time"
)

type Set struct {
	Id             uint
	Type           SetType
	SetInformation json.RawMessage
	Hash           string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
