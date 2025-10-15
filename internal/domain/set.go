package domain

import (
	"encoding/json"
	"time"
)

type SetType int

const (
	Straight SetType = iota
	Drop
	Super
	Pyramid
)

type Set struct {
	Id             uint
	Hash           string
	Type           SetType
	setInformation json.RawMessage
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
