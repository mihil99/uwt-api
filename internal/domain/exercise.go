package domain

import "time"

type Exercise struct {
	Id          uint
	UserId      *uint
	Title       string
	Description *string
	UserSourced bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ExerciseResponse struct {
	ObfuscatedId     uint      `json:"id"`
	ObfuscatedUserId *uint     `json:"userId,omitempty"`
	Title            string    `json:"title"`
	Description      *string   `json:"description,omitempty"`
	CreatedAt        time.Time `json:"createdAt"`
	UpdatedAt        time.Time `json:"updatedAt"`
}

type CreateExerciseRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
}

type UpdateExerciseRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
}

type CreatedExerciseResponse = ExerciseResponse

type UpdatedExerciseResponse = CreatedExerciseResponse
