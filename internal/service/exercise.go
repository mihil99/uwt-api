// Package service provides business logic layer implementations.
package service

import (
	"context"
	"strings"

	"github.com/mihil99/uwt-api/internal/domain"
)

// exerciseService is the implementation of domain.ExerciseService.
// Handles exercise business logic including validation and data transformation.
type exerciseService struct {
	repo domain.ExerciseRepository
}

// NewExerciseService creates a new exercise service with the given repository.
func NewExerciseService(repo domain.ExerciseRepository) domain.ExerciseService {
	return &exerciseService{
		repo: repo,
	}
}

// Create creates a new exercise.
// Validates and trims the title before creation.
// Returns error if title is empty or creation fails.
// TODO: needs validation
func (s *exerciseService) Create(ctx context.Context, exerciseCreate *domain.ExerciseCreate) (*domain.ExerciseCreateResponse, error) {
	exerciseCreate.Title = strings.TrimSpace(exerciseCreate.Title)

	if exerciseCreate.Title == "" {
		return nil, &domain.ValidationError{Field: "title", Message: "Title is required"}
	}

	exercise := domain.Exercise{
		Title:       strings.TrimSpace(exerciseCreate.Title),
		Description: exerciseCreate.Description,
		IsPublic:    exerciseCreate.IsPublic,
	}
	if err := s.repo.Create(ctx, &exercise); err != nil {
		return nil, err
	}
	response := &domain.ExerciseCreateResponse{
		Id:          domain.Id(exercise.Id),
		UserId:      (*domain.Id)(exercise.UserId),
		Title:       exercise.Title,
		Description: exercise.Description,
		IsPublic:    exercise.IsPublic,
		CreatedAt:   exercise.CreatedAt,
		UpdatedAt:   exercise.UpdatedAt,
		DeletedAt:   exercise.DeletedAt,
	}
	return response, nil
}

// GetById retrieves an exercise by ID.
// Returns error if exercise not found.
func (s *exerciseService) GetById(ctx context.Context, id uint64) (*domain.ExerciseResponse, error) {
	exercise, err := s.repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	response := &domain.ExerciseResponse{
		Id:          domain.Id(exercise.Id),
		UserId:      (*domain.Id)(exercise.UserId),
		Title:       exercise.Title,
		Description: exercise.Description,
		IsPublic:    exercise.IsPublic,
		CreatedAt:   exercise.CreatedAt,
		UpdatedAt:   exercise.UpdatedAt,
		DeletedAt:   exercise.DeletedAt,
	}
	return response, nil
}

// List retrieves a paginated list of exercises.
// Limit defaults to 50, offset defaults to 0 if not provided.
// Returns empty slice if no exercises found.
func (s *exerciseService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.ExerciseResponse, error) {
	exercises, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	var responses []domain.ExerciseResponse
	for _, exercise := range exercises {
		response := domain.ExerciseResponse{
			Id:          domain.Id(exercise.Id),
			UserId:      (*domain.Id)(exercise.UserId),
			Title:       exercise.Title,
			Description: exercise.Description,
			IsPublic:    exercise.IsPublic,
			CreatedAt:   exercise.CreatedAt,
			UpdatedAt:   exercise.UpdatedAt,
			DeletedAt:   exercise.DeletedAt,
		}
		responses = append(responses, response)
	}
	return responses, nil
}

// Update modifies an existing exercise.
// Validates and trims the title if provided.
// Returns error if title is empty or update fails.
func (s *exerciseService) Update(ctx context.Context, id uint64, exerciseUpdate *domain.ExerciseUpdate) (*domain.ExerciseUpdateResponse, error) {
	if exerciseUpdate.Title != nil {
		*exerciseUpdate.Title = strings.TrimSpace(*exerciseUpdate.Title)
		if *exerciseUpdate.Title == "" {
			return nil, &domain.ValidationError{Field: "title", Message: "Title cannot be empty"}
		}
	}

	patch := &domain.ExercisePatch{
		Title:       exerciseUpdate.Title,
		Description: exerciseUpdate.Description,
		IsPublic:    exerciseUpdate.IsPublic,
	}

	exercise, err := s.repo.Update(ctx, id, patch)
	if err != nil {
		return nil, err
	}
	response := &domain.ExerciseUpdateResponse{
		Id:          domain.Id(exercise.Id),
		UserId:      (*domain.Id)(exercise.UserId),
		Title:       exercise.Title,
		Description: exercise.Description,
		IsPublic:    exercise.IsPublic,
		CreatedAt:   exercise.CreatedAt,
		UpdatedAt:   exercise.UpdatedAt,
		DeletedAt:   exercise.DeletedAt,
	}
	return response, nil
}

// Delete performs a soft delete on an exercise.
// Returns error if exercise not found or deletion fails.
func (s *exerciseService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(ctx, id)
}
