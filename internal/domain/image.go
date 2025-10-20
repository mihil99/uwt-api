package domain

type BaseImage struct {
	Id   uint
	Url  string
	Hash string
	TimeTracking
}

type UserImage struct {
	BaseImage
	UserId uint
}

type ExerciseImage struct {
	BaseImage
	ExerciseId uint
	OrderIndex uint8
}

type WorkoutImage struct {
	BaseImage
	WorkoutId  uint
	OrderIndex uint8
}
