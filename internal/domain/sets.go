package domain

import (
	"encoding/json"
)

type Set struct {
	Id             uint
	Type           SetType
	SetInformation json.RawMessage
	Hash           string
	TimeTracking
}
