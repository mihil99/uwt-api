package domain

type Workout struct {
	Id     uint
	UserId uint
	Title  string
	TimeTracking
}
