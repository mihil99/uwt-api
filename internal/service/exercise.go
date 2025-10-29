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

func (s *exerciseService) Create(ctx context.Context, exerciseCreate *domain.ExerciseCreate) error {
	exercise := domain.Exercise{
		Title:       exerciseCreate.Title,
		Description: exerciseCreate.Description,
		IsPublic:    exerciseCreate.IsPublic,
	}
	return s.repo.Create(ctx, &exercise)
}

func (s *exerciseService) GetById(ctx context.Context, id uint64) (*domain.Exercise, error) {
	return s.repo.GetById(ctx, id)
}

func (s *exerciseService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.Exercise, error) {
	return s.repo.List(ctx, limit, offset)
}

func (s *exerciseService) Update(ctx context.Context, id uint64, exercise *domain.ExerciseUpdate) (*domain.Exercise, error) {
	return s.repo.Update(ctx, id, exercise)
}

func (s *exerciseService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(ctx, id)
}
