// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"database/sql/driver"
	"fmt"
	"strconv"
	"strings"
)

// SetType represents the type of exercise set.
type SetType int

// SetType enum values.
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

// TrackingStatus represents the status of a tracked workout or workout item.
type TrackingStatus int

// TrackingStatus enum values.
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

// ImageType represents the type of image.
type ImageType int

// ImageType enum values.
const (
	ImageTypeUnknown ImageType = iota
	ImageTypeUser
	ImageTypeExercise
	ImageTypeWorkout
)

var imageTypeToString = map[ImageType]string{
	ImageTypeUnknown:  "UNKNOWN",
	ImageTypeUser:     "USER",
	ImageTypeExercise: "EXERCISE",
	ImageTypeWorkout:  "WORKOUT",
}
var stringToImageType = map[string]ImageType{}

// AuthType represents the authentication method used by a user.
type AuthType int

// AuthType enum values.
const (
	AuthTypeUnknown AuthType = iota
	AuthTypeGoogle
	AuthTypeFacebook
	AuthTypeBasic
)

var authTypeToString = map[AuthType]string{
	AuthTypeUnknown:  "UNKNOWN",
	AuthTypeGoogle:   "GOOGLE",
	AuthTypeFacebook: "FACEBOOK",
	AuthTypeBasic:    "BASIC",
}
var stringToAuthType = map[string]AuthType{}

// BodyPart represents the primary body part targeted by an exercise.
type BodyPart int

// BodyPart enum values.
const (
	BodyPartUnknown BodyPart = iota
	BodyPartChest
	BodyPartBack
	BodyPartLegs
	BodyPartShoulders
	BodyPartArms
	BodyPartCore
	BodyPartFullBody
)

var bodyPartToString = map[BodyPart]string{
	BodyPartUnknown:   "UNKNOWN",
	BodyPartChest:     "CHEST",
	BodyPartBack:      "BACK",
	BodyPartLegs:      "LEGS",
	BodyPartShoulders: "SHOULDERS",
	BodyPartArms:      "ARMS",
	BodyPartCore:      "CORE",
	BodyPartFullBody:  "FULL_BODY",
}
var stringToBodyPart = map[string]BodyPart{}

// ExerciseType represents the category of movement for an exercise.
type ExerciseType int

// ExerciseType enum values.
const (
	ExerciseTypeUnknown ExerciseType = iota
	ExerciseTypeStrength
	ExerciseTypeCardio
	ExerciseTypeMobility
	ExerciseTypePlyometric
)

var exerciseTypeToString = map[ExerciseType]string{
	ExerciseTypeUnknown:    "UNKNOWN",
	ExerciseTypeStrength:   "STRENGTH",
	ExerciseTypeCardio:     "CARDIO",
	ExerciseTypeMobility:   "MOBILITY",
	ExerciseTypePlyometric: "PLYOMETRIC",
}
var stringToExerciseType = map[string]ExerciseType{}

// Equipment represents the primary equipment used for an exercise.
type Equipment int

// Equipment enum values.
const (
	EquipmentUnknown Equipment = iota
	EquipmentBarbell
	EquipmentDumbbell
	EquipmentKettlebell
	EquipmentMachine
	EquipmentCable
	EquipmentBodyweight
	EquipmentResistanceBand
	EquipmentOther
)

var equipmentToString = map[Equipment]string{
	EquipmentUnknown:        "UNKNOWN",
	EquipmentBarbell:        "BARBELL",
	EquipmentDumbbell:       "DUMBBELL",
	EquipmentKettlebell:     "KETTLEBELL",
	EquipmentMachine:        "MACHINE",
	EquipmentCable:          "CABLE",
	EquipmentBodyweight:     "BODYWEIGHT",
	EquipmentResistanceBand: "RESISTANCE_BAND",
	EquipmentOther:          "OTHER",
}
var stringToEquipment = map[string]Equipment{}

func init() {
	for k, v := range setTypeToString {
		stringToSetType[v] = k
	}
	for k, v := range trackingStatusToString {
		stringToTrackingStatus[v] = k
	}
	for k, v := range imageTypeToString {
		stringToImageType[v] = k
	}
	for k, v := range authTypeToString {
		stringToAuthType[v] = k
	}
	for k, v := range bodyPartToString {
		stringToBodyPart[v] = k
	}
	for k, v := range exerciseTypeToString {
		stringToExerciseType[v] = k
	}
	for k, v := range equipmentToString {
		stringToEquipment[v] = k
	}
}

// String returns the string representation of SetType.
func (s SetType) String() string {
	str, ok := setTypeToString[s]
	if !ok {
		return setTypeToString[SetTypeUnknown]
	}
	return str
}

// String returns the string representation of TrackingStatus.
func (t TrackingStatus) String() string {
	str, ok := trackingStatusToString[t]
	if !ok {
		return trackingStatusToString[TrackingStatusUnknown]
	}
	return str
}

// String returns the string representation of ImageType.
func (i ImageType) String() string {
	str, ok := imageTypeToString[i]
	if !ok {
		return imageTypeToString[ImageTypeUnknown]
	}
	return str
}

// String returns the string representation of AuthType.
func (a AuthType) String() string {
	str, ok := authTypeToString[a]
	if !ok {
		return authTypeToString[AuthTypeUnknown]
	}
	return str
}

// String returns the string representation of BodyPart.
func (b BodyPart) String() string {
	str, ok := bodyPartToString[b]
	if !ok {
		return bodyPartToString[BodyPartUnknown]
	}
	return str
}

// String returns the string representation of ExerciseType.
func (e ExerciseType) String() string {
	str, ok := exerciseTypeToString[e]
	if !ok {
		return exerciseTypeToString[ExerciseTypeUnknown]
	}
	return str
}

// String returns the string representation of Equipment.
func (e Equipment) String() string {
	str, ok := equipmentToString[e]
	if !ok {
		return equipmentToString[EquipmentUnknown]
	}
	return str
}

// ParseBodyPart parses a body part from its enum name or numeric API value.
func ParseBodyPart(value string) (BodyPart, error) {
	parsed, err := parseEnum(value, stringToBodyPart, bodyPartToString)
	if err != nil {
		return BodyPartUnknown, err
	}
	return BodyPart(parsed), nil
}

// ParseExerciseType parses an exercise type from its enum name or numeric API value.
func ParseExerciseType(value string) (ExerciseType, error) {
	parsed, err := parseEnum(value, stringToExerciseType, exerciseTypeToString)
	if err != nil {
		return ExerciseTypeUnknown, err
	}
	return ExerciseType(parsed), nil
}

// ParseEquipment parses equipment from its enum name or numeric API value.
func ParseEquipment(value string) (Equipment, error) {
	parsed, err := parseEnum(value, stringToEquipment, equipmentToString)
	if err != nil {
		return EquipmentUnknown, err
	}
	return Equipment(parsed), nil
}

func parseEnum[T ~int](value string, fromString map[string]T, toString map[T]string) (T, error) {
	normalized := strings.ToUpper(strings.TrimSpace(value))
	var zero T
	if normalized == "" {
		return zero, fmt.Errorf("empty enum value")
	}

	if parsed, err := strconv.ParseInt(normalized, 10, 32); err == nil {
		enumValue := T(parsed)
		if _, ok := toString[enumValue]; ok {
			return enumValue, nil
		}
		return zero, fmt.Errorf("invalid enum value %q", value)
	}

	enumValue, ok := fromString[normalized]
	if !ok {
		return zero, fmt.Errorf("invalid enum value %q", value)
	}
	return enumValue, nil
}

// Value implements driver.Valuer interface for SetType.
// Converts SetType to string for database storage.
func (s SetType) Value() (driver.Value, error) {
	str, ok := setTypeToString[s]
	if !ok {
		return nil, fmt.Errorf("invalid SetType: %d", s)
	}
	return str, nil
}

// Value implements driver.Valuer interface for TrackingStatus.
// Converts TrackingStatus to string for database storage.
func (t TrackingStatus) Value() (driver.Value, error) {
	str, ok := trackingStatusToString[t]
	if !ok {
		return nil, fmt.Errorf("invalid TrackingStatus: %d", t)
	}
	return str, nil
}

// Value implements driver.Valuer interface for ImageType.
// Converts ImageType to string for database storage.
func (i ImageType) Value() (driver.Value, error) {
	str, ok := imageTypeToString[i]
	if !ok {
		return nil, fmt.Errorf("invalid ImageType: %d", i)
	}
	return str, nil
}

// Value implements driver.Valuer interface for AuthType.
// Converts AuthType to string for database storage.
func (a AuthType) Value() (driver.Value, error) {
	str, ok := authTypeToString[a]
	if !ok {
		return nil, fmt.Errorf("invalid AuthType: %d", a)
	}
	return str, nil
}

// Value implements driver.Valuer interface for BodyPart.
// Converts BodyPart to string for database storage.
func (b BodyPart) Value() (driver.Value, error) {
	str, ok := bodyPartToString[b]
	if !ok {
		return nil, fmt.Errorf("invalid BodyPart: %d", b)
	}
	return str, nil
}

// Value implements driver.Valuer interface for ExerciseType.
// Converts ExerciseType to string for database storage.
func (e ExerciseType) Value() (driver.Value, error) {
	str, ok := exerciseTypeToString[e]
	if !ok {
		return nil, fmt.Errorf("invalid ExerciseType: %d", e)
	}
	return str, nil
}

// Value implements driver.Valuer interface for Equipment.
// Converts Equipment to string for database storage.
func (e Equipment) Value() (driver.Value, error) {
	str, ok := equipmentToString[e]
	if !ok {
		return nil, fmt.Errorf("invalid Equipment: %d", e)
	}
	return str, nil
}

// Scan implements sql.Scanner interface for SetType.
// Converts database string value to SetType enum.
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

// Scan implements sql.Scanner interface for TrackingStatus.
// Converts database string value to TrackingStatus enum.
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

// Scan implements sql.Scanner interface for ImageType.
// Converts database string value to ImageType enum.
func (i *ImageType) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan NULL into ImageType")
	}

	var strVal string
	switch v := value.(type) {
	case []byte:
		strVal = string(v)
	case string:
		strVal = v
	default:
		return fmt.Errorf("cannot scan type %T into ImageType", value)
	}

	imageType, ok := stringToImageType[strVal]
	if !ok {
		*i = ImageTypeUnknown
		return fmt.Errorf("unknown ImageType value %s", strVal)
	}

	*i = imageType
	return nil
}

// Scan implements sql.Scanner interface for AuthType.
// Converts database string value to AuthType enum.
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

// Scan implements sql.Scanner interface for BodyPart.
// Converts database string value to BodyPart enum.
func (b *BodyPart) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan NULL into BodyPart")
	}

	var strVal string
	switch v := value.(type) {
	case []byte:
		strVal = string(v)
	case string:
		strVal = v
	default:
		return fmt.Errorf("cannot scan type %T into BodyPart", value)
	}

	bodyPart, ok := stringToBodyPart[strVal]
	if !ok {
		*b = BodyPartUnknown
		return fmt.Errorf("unknown BodyPart value %s", strVal)
	}

	*b = bodyPart
	return nil
}

// Scan implements sql.Scanner interface for ExerciseType.
// Converts database string value to ExerciseType enum.
func (e *ExerciseType) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan NULL into ExerciseType")
	}

	var strVal string
	switch v := value.(type) {
	case []byte:
		strVal = string(v)
	case string:
		strVal = v
	default:
		return fmt.Errorf("cannot scan type %T into ExerciseType", value)
	}

	exerciseType, ok := stringToExerciseType[strVal]
	if !ok {
		*e = ExerciseTypeUnknown
		return fmt.Errorf("unknown ExerciseType value %s", strVal)
	}

	*e = exerciseType
	return nil
}

// Scan implements sql.Scanner interface for Equipment.
// Converts database string value to Equipment enum.
func (e *Equipment) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan NULL into Equipment")
	}

	var strVal string
	switch v := value.(type) {
	case []byte:
		strVal = string(v)
	case string:
		strVal = v
	default:
		return fmt.Errorf("cannot scan type %T into Equipment", value)
	}

	equipment, ok := stringToEquipment[strVal]
	if !ok {
		*e = EquipmentUnknown
		return fmt.Errorf("unknown Equipment value %s", strVal)
	}

	*e = equipment
	return nil
}
