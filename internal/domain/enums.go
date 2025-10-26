package domain

import (
	"database/sql/driver"
	"fmt"
)

type SetType int

const (
	SetTypeUnknown SetType = iota
	SetTypeStraight
	SetTypeDrop
	SetTypeSuper
	SetTypePyramid
)

var setTypeToString = map[SetType]string{
	SetTypeUnknown:  "UNKNOWN",
	SetTypeStraight: "STRAIGHT",
	SetTypeDrop:     "DROP",
	SetTypeSuper:    "SUPER",
	SetTypePyramid:  "PYRAMID",
}
var stringToSetType = map[string]SetType{}

type TrackingStatus int

const (
	TrackingStatusUnknown TrackingStatus = iota
	TrackingStatusPlanned
	TrackingStatusCurrent
	TrackingStatusDone
	TrackingStatusChanged
)

var trackingStatusToString = map[TrackingStatus]string{
	TrackingStatusUnknown: "UNKNOWN",
	TrackingStatusPlanned: "PLANNED",
	TrackingStatusCurrent: "CURRENT",
	TrackingStatusDone:    "DONE",
	TrackingStatusChanged: "CHANGED",
}
var stringToTrackingStatus = map[string]TrackingStatus{}

func init() {
	for k, v := range setTypeToString {
		stringToSetType[v] = k
	}
	for k, v := range trackingStatusToString {
		stringToTrackingStatus[v] = k
	}
}

func (s SetType) Value() (driver.Value, error) {
	str, ok := setTypeToString[s]
	if !ok {
		return nil, fmt.Errorf("invalid SetType: %d", s)
	}
	return str, nil
}

func (t TrackingStatus) Value() (driver.Value, error) {
	str, ok := trackingStatusToString[t]
	if !ok {
		return nil, fmt.Errorf("invalid SetType: %d", t)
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
		return fmt.Errorf("Unknown SetType: %s", string(b))
	}

	*s = val
	return nil
}

func (t *TrackingStatus) Scan(value any) error {
	b, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("Type assertion to []byte failed for TrackingStatus")
	}

	val, ok := stringToTrackingStatus[string(b)]
	if !ok {
		*t = TrackingStatusUnknown
		return fmt.Errorf("Unknown TrackingStatus: %s", string(b))
	}

	*t = val
	return nil
}
