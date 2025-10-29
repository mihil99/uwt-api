package domain

import (
	"encoding/json"
)

type Set struct {
	Id             uint64
	Type           SetType
	SetInformation json.RawMessage
	Hash           string
	TimeStamps
}
