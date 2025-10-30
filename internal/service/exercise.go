package service

import (
	"context"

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
	exercise := domain.Exercise{
		Title:       exerciseCreate.Title,
		Description: exerciseCreate.Description,
		IsPublic:    exerciseCreate.IsPublic,
	}
	if err := s.repo.Create(ctx, &exercise); err != nil {
		return nil, err
	}
	response := &domain.ExerciseCreateResponse{
		ObfuscatedId:     domain.Id(exercise.Id),
		ObfuscatedUserId: (*domain.Id)(exercise.UserId),
		Title:            exercise.Title,
		Description:      exercise.Description,
		IsPublic:         exercise.IsPublic,
		CreatedAt:        exercise.CreatedAt,
		UpdatedAt:        exercise.UpdatedAt,
		DeletedAt:        exercise.DeletedAt,
	}
	return response, nil
}

func (s *exerciseService) GetById(ctx context.Context, id uint64) (*domain.ExerciseResponse, error) {
	exercise, err := s.repo.GetById(ctx, id)
	if err != nil {
		return nil, err
	}
	response := &domain.ExerciseResponse{
		ObfuscatedId:     domain.Id(exercise.Id),
		ObfuscatedUserId: (*domain.Id)(exercise.UserId),
		Title:            exercise.Title,
		Description:      exercise.Description,
		IsPublic:         exercise.IsPublic,
		CreatedAt:        exercise.CreatedAt,
		UpdatedAt:        exercise.UpdatedAt,
		DeletedAt:        exercise.DeletedAt,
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
			ObfuscatedId:     domain.Id(exercise.Id),
			ObfuscatedUserId: (*domain.Id)(exercise.UserId),
			Title:            exercise.Title,
			Description:      exercise.Description,
			IsPublic:         exercise.IsPublic,
			CreatedAt:        exercise.CreatedAt,
			UpdatedAt:        exercise.UpdatedAt,
			DeletedAt:        exercise.DeletedAt,
		}
		responses = append(responses, response)
	}
	return responses, nil
}

func (s *exerciseService) Update(ctx context.Context, id uint64, exerciseUpdate *domain.ExerciseUpdate) (*domain.ExerciseUpdateResponse, error) {
	// Convert DTO to patch entity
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
		ObfuscatedId:     domain.Id(exercise.Id),
		ObfuscatedUserId: (*domain.Id)(exercise.UserId),
		Title:            exercise.Title,
		Description:      exercise.Description,
		IsPublic:         exercise.IsPublic,
		CreatedAt:        exercise.CreatedAt,
		UpdatedAt:        exercise.UpdatedAt,
		DeletedAt:        exercise.DeletedAt,
	}
	return response, nil
}

func (s *exerciseService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(ctx, id)
}
