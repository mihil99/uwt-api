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

type AuthType int

const (
	AuthTypeGoogle AuthType = iota
	AuthTypeFacebook
	AuthTypeBasic
	AuthTypeUnknown
)

var authTypeToString = map[AuthType]string{
	AuthTypeGoogle:   "GOOGLE",
	AuthTypeFacebook: "FACEBOOK",
	AuthTypeBasic:    "BASIC",
	AuthTypeUnknown:  "UNKNOWN",
}
var stringToAuthType = map[string]AuthType{}

func init() {
	for k, v := range setTypeToString {
		stringToSetType[v] = k
	}
	for k, v := range trackingStatusToString {
		stringToTrackingStatus[v] = k
	}
	for k, v := range authTypeToString {
		stringToAuthType[v] = k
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

func (a AuthType) Value() (driver.Value, error) {
	str, ok := authTypeToString[a]
	if !ok {
		return nil, fmt.Errorf("invalid AuthType: %d", a)
	}
	return str, nil
}

func (s *SetType) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan NULL into SetType")
	}

	var strVal string
	switch v := value.(type) {
	case []byte:
		strVal = string(v)
	case string:
		strVal = v
	default:
		return fmt.Errorf("cannot scan type %T into SetType", value)
	}

	setType, ok := stringToSetType[strVal]
	if !ok {
		*s = SetTypeUnknown
		return fmt.Errorf("unknown SetType value %s", strVal)
	}

	*s = setType
	return nil
}

func (t *TrackingStatus) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan NULL into TrackingStatus")
	}

	var strVal string
	switch v := value.(type) {
	case []byte:
		strVal = string(v)
	case string:
		strVal = v
	default:
		return fmt.Errorf("cannot scan type %T into TrackingStatus", value)
	}

	trackingStatus, ok := stringToTrackingStatus[strVal]
	if !ok {
		*t = TrackingStatusUnknown
		return fmt.Errorf("unknown TrackingStatus value %s", strVal)
	}

	*t = trackingStatus
	return nil
}

func (a *AuthType) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan NULL into AuthType")
	}

	var strVal string
	switch v := value.(type) {
	case []byte:
		strVal = string(v)
	case string:
		strVal = v
	default:
		return fmt.Errorf("cannot scan type %T into AuthType", value)
	}

	authType, ok := stringToAuthType[strVal]
	if !ok {
		*a = AuthTypeUnknown
		return fmt.Errorf("unknown AuthType value %s", strVal)
	}

	*a = authType
	return nil
}
