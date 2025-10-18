package domain

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"
)

type SetType int

const (
	SetTypeUnknown SetType = iota
	SetTypeStraight
	SetTypeDrop
	SetTypeSuper
	SetTypePyramid
)

type Set struct {
	Id             uint
	Type           SetType
	Hash           string
	SetInformation json.RawMessage
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

var setTypeToString = map[SetType]string{
	SetTypeUnknown:  "UNKOWN",
	SetTypeStraight: "STRAIGHT",
	SetTypeDrop:     "DROP",
	SetTypeSuper:    "SUPER",
	SetTypePyramid:  "PYRAMID",
}

var stringToSetType = map[string]SetType{}

func init() {
	for k, v := range setTypeToString {
		stringToSetType[v] = k
	}
}

func (s SetType) Value() (driver.Value, error) {
	str, ok := setTypeToString[s]
	if !ok {
		return nil, fmt.Errorf("invalid SetType: %d", s)
	}
	return str, nil
}

func (s *SetType) Scan(value any) error {
	b, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("Type assertion to []byte failed for SetType")
	}

	val, ok := stringToSetType[string(b)]
	if !ok {
		*s = SetTypeUnknown
		return fmt.Errorf("Unkown SetType: %s", string(b))
	}

	*s = val
	return nil
}
