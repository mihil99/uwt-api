package service

import (
	"context"
	"strings"

	"github.com/mihil99/uwt-api/internal/domain"
)

type exerciseService struct {
	repo domain.ExerciseRepository
}

func NewExerciseService(repo domain.ExerciseRepository) domain.ExerciseService {
	return &exerciseService{
		repo: repo,
	}
}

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

func (s *exerciseService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(ctx, id)
}
