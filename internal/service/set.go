// Package service provides business logic layer implementations.
package service

import (
	"context"
	"errors"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/rs/zerolog"
)

// setService is the implementation of domain.SetService.
type setService struct {
	repo   domain.SetRepository
	logger *zerolog.Logger
}

// NewSetService creates a new set service with the given repository.
func NewSetService(repo domain.SetRepository, logger *zerolog.Logger) domain.SetService {
	childLogger := logger.With().Str("service", "set").Logger()
	return &setService{
		repo:   repo,
		logger: &childLogger,
	}
}

// Create creates a new set row pointing to deduplicated set_information.
func (s *setService) Create(ctx context.Context, setCreate *domain.SetCreate) (*domain.SetResponse, error) {
	if setCreate == nil {
		return nil, &domain.ValidationError{Field: "set", Message: "Set payload is required"}
	}

	info, err := s.findOrCreateSetInformation(ctx, setCreate.Type, setCreate.SetInformation)
	if err != nil {
		return nil, err
	}

	set := domain.Set{
		SetInformationId: info.Id,
	}
	if err := s.repo.Create(ctx, &set); err != nil {
		s.logger.Error().Err(err).Str("operation", "create").Msg("failed to create set")
		return nil, &domain.InternalServerError{Message: "Failed to create set"}
	}

	createdSet, err := s.repo.GetById(ctx, set.Id)
	if err != nil {
		s.logger.Error().Err(err).Str("operation", "get_by_id_after_create").Uint64("id", set.Id).Msg("failed to load created set")
		return nil, &domain.InternalServerError{Message: "Failed to create set"}
	}

	return toSetResponse(createdSet), nil
}

// GetById retrieves a set by ID.
func (s *setService) GetById(ctx context.Context, id uint64) (*domain.SetResponse, error) {
	set, err := s.repo.GetById(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeSet, Id: id}
		}
		s.logger.Error().Err(err).Str("operation", "get_by_id").Uint64("id", id).Msg("failed to retrieve set")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve set"}
	}
	return toSetResponse(set), nil
}

// List retrieves a paginated list of sets.
func (s *setService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.SetResponse, error) {
	sets, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		s.logger.Error().Err(err).Str("operation", "list").Msg("failed to list sets")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve sets"}
	}

	response := make([]domain.SetResponse, 0, len(sets))
	for _, set := range sets {
		response = append(response, *toSetResponse(set))
	}
	return response, nil
}

// Update changes a set's set_information pointer (copy-on-write).
func (s *setService) Update(ctx context.Context, id uint64, setUpdate *domain.SetUpdate) (*domain.SetResponse, error) {
	if setUpdate == nil {
		return nil, &domain.ValidationError{Field: "set", Message: "Set payload is required"}
	}

	info, err := s.findOrCreateSetInformation(ctx, setUpdate.Type, setUpdate.SetInformation)
	if err != nil {
		return nil, err
	}

	updatedSet, err := s.repo.Update(ctx, id, info.Id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, &domain.NotFoundError{EntityType: domain.EntityTypeSet, Id: id}
		}
		s.logger.Error().Err(err).Str("operation", "update").Uint64("id", id).Msg("failed to update set")
		return nil, &domain.InternalServerError{Message: "Failed to update set"}
	}
	return toSetResponse(updatedSet), nil
}

// Delete performs a soft delete on a set.
func (s *setService) Delete(ctx context.Context, id uint64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return &domain.NotFoundError{EntityType: domain.EntityTypeSet, Id: id}
		}
		s.logger.Error().Err(err).Str("operation", "delete").Uint64("id", id).Msg("failed to delete set")
		return &domain.InternalServerError{Message: "Failed to delete set"}
	}
	return nil
}

func (s *setService) findOrCreateSetInformation(ctx context.Context, setType domain.SetType, rawSetInformation []byte) (*domain.SetInformationRecord, error) {
	normalized, err := domain.NormalizeSetInformation(setType, rawSetInformation)
	if err != nil {
		return nil, &domain.ValidationError{Field: "setInformation", Message: err.Error()}
	}

	hash, err := domain.HashSetConfiguration(setType, normalized)
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to hash set configuration")
		return nil, &domain.InternalServerError{Message: "Failed to process set configuration"}
	}

	info, err := s.repo.GetSetInformationByHash(ctx, hash)
	if err == nil {
		return info, nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		s.logger.Error().Err(err).Str("operation", "get_set_information_by_hash").Msg("failed to retrieve set information")
		return nil, &domain.InternalServerError{Message: "Failed to retrieve set information"}
	}

	info = &domain.SetInformationRecord{
		Type:           setType,
		SetInformation: normalized,
		Hash:           hash,
	}
	if err := s.repo.CreateSetInformation(ctx, info); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			// Lost a race to another writer creating the same hash.
			conflictingInfo, conflictErr := s.repo.GetSetInformationByHash(ctx, hash)
			if conflictErr == nil {
				return conflictingInfo, nil
			}
			s.logger.Error().
				Err(conflictErr).
				Str("operation", "get_set_information_by_hash_after_conflict").
				Msg("failed to resolve set information dedupe race")
		}
		s.logger.Error().Err(err).Str("operation", "create_set_information").Msg("failed to create set information")
		return nil, &domain.InternalServerError{Message: "Failed to create set information"}
	}
	return info, nil
}

func toSetResponse(set *domain.Set) *domain.SetResponse {
	return &domain.SetResponse{
		Id:             domain.Id(set.Id),
		Type:           set.Type,
		SetInformation: set.SetInformation,
		CreatedAt:      set.CreatedAt,
		UpdatedAt:      set.UpdatedAt,
	}
}
