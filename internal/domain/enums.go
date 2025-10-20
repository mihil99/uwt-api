package domain

type SetType int

const (
	SetTypeUnknown SetType = iota
	SetTypeStraight
	SetTypeDrop
	SetTypeSuper
	SetTypePyramid
)

type TrackingStatus int

const (
	TrackingStatusUnknown TrackingStatus = iota
	TrackingStatusPlanned
	TrackingStatusCurrent
	TrackingStatusDone
	TrackingStatusChanged
)
