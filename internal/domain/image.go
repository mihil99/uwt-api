package domain

type BaseImage struct {
	Id   int
	Url  string
	Hash string
	TimeTracking
}

type UserImage struct {
	BaseImage
	UserId int
}

type ExerciseImage struct {
	BaseImage
	ExerciseId int
	OrderIndex int8
}

type WorkoutImage struct {
	BaseImage
	WorkoutId  int
	OrderIndex int8
}
