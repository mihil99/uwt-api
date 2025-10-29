package domain

type BaseImage struct {
	Id   uint64
	Url  string
	Hash string
	TimeStamps
}

type UserImage struct {
	BaseImage
	UserId uint64
}

type ExerciseImage struct {
	BaseImage
	ExerciseId uint64
	OrderIndex uint8
}

type WorkoutImage struct {
	BaseImage
	WorkoutId  uint64
	OrderIndex uint8
}
