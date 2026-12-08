package service

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	"github.com/mihil99/uwt-api/internal/domain"
	"github.com/mihil99/uwt-api/internal/repository"
	"github.com/rs/zerolog"
)

type userService struct {
	repo   domain.UserRepository
	logger *zerolog.Logger
}

// NewUserService creates a user service with sanitized profile responses.
func NewUserService(repo domain.UserRepository, logger *zerolog.Logger) domain.UserService {
	childLogger := logger.With().Str("service", "user").Logger()
	return &userService{
		repo:   repo,
		logger: &childLogger,
	}
}

// Create creates a basic-auth user account and returns a sanitized profile.
func (s *userService) Create(ctx context.Context, userCreate *domain.UserCreate) (*domain.UserResponse, error) {
	if userCreate == nil {
		return nil, &domain.ValidationError{Field: "user", Message: "User payload is required"}
	}

	email, err := normalizeEmail(userCreate.Email)
	if err != nil {
		return nil, err
	}
	if err := validatePassword(userCreate.Password); err != nil {
		return nil, err
	}

	hashedPassword, err := hashPassword(userCreate.Password)
	if err != nil {
		s.logger.Error().Err(err).Msg("failed to hash password")
		return nil, &domain.InternalServerError{Message: "Failed to create user"}
	}

	user := domain.User{
		Email:        &email,
		PasswordHash: &hashedPassword,
		AuthType:     domain.AuthTypeBasic,
	}
	if err := s.repo.Create(ctx, &user); err != nil {
		return nil, s.mapUserRepoError(err, user.Id, "create")
	}
	return toUserResponse(&user), nil
}

// GetById returns a sanitized user profile for authenticated requests.
func (s *userService) GetById(ctx context.Context, id uint64) (*domain.UserResponse, error) {
	if _, ok := domain.UserIDFromContext(ctx); !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	user, err := s.repo.GetById(ctx, id)
	if err != nil {
		return nil, s.mapUserRepoError(err, id, "get_by_id")
	}
	return toUserResponse(user), nil
}

// List returns sanitized user profiles for authenticated requests.
func (s *userService) List(ctx context.Context, limit *uint, offset *uint) ([]domain.UserResponse, error) {
	if _, ok := domain.UserIDFromContext(ctx); !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}

	users, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, s.mapUserRepoError(err, 0, "list")
	}

	response := make([]domain.UserResponse, 0, len(users))
	for _, user := range users {
		response = append(response, *toUserResponse(user))
	}
	return response, nil
}

// Update changes the authenticated user's own profile fields.
func (s *userService) Update(ctx context.Context, id uint64, userUpdate *domain.UserUpdate) (*domain.UserResponse, error) {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return nil, &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}
	if actorUserId != id {
		return nil, &domain.ForbiddenError{Message: "You can only update your own user profile"}
	}
	if userUpdate == nil {
		return nil, &domain.ValidationError{Field: "user", Message: "User payload is required"}
	}

	patch := &domain.UserPatch{}
	if userUpdate.Email != nil {
		email, err := normalizeEmail(*userUpdate.Email)
		if err != nil {
			return nil, err
		}
		patch.Email = &email
	}
	if userUpdate.Password != nil {
		if err := validatePassword(*userUpdate.Password); err != nil {
			return nil, err
		}
		hashedPassword, err := hashPassword(*userUpdate.Password)
		if err != nil {
			s.logger.Error().Err(err).Msg("failed to hash password")
			return nil, &domain.InternalServerError{Message: "Failed to update user"}
		}
		patch.PasswordHash = &hashedPassword
	}
	if patch.Email == nil && patch.PasswordHash == nil {
		return nil, &domain.ValidationError{Field: "user", Message: "At least one field is required"}
	}

	user, err := s.repo.Update(ctx, id, patch)
	if err != nil {
		return nil, s.mapUserRepoError(err, id, "update")
	}
	return toUserResponse(user), nil
}

// Delete soft-deletes the authenticated user's own account.
func (s *userService) Delete(ctx context.Context, id uint64) error {
	actorUserId, ok := domain.UserIDFromContext(ctx)
	if !ok {
		return &domain.UnauthorizedError{Message: "Missing authenticated user context"}
	}
	if actorUserId != id {
		return &domain.ForbiddenError{Message: "You can only delete your own user profile"}
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		return s.mapUserRepoError(err, id, "delete")
	}
	return nil
}

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" {
		return "", &domain.ValidationError{Field: "email", Message: "Email is required"}
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", &domain.ValidationError{Field: "email", Message: "Email must be valid"}
	}
	return email, nil
}

func validatePassword(password string) error {
	if len(password) < 8 {
		return &domain.ValidationError{Field: "password", Message: "Password must be at least 8 characters"}
	}
	if len(password) > 64 {
		return &domain.ValidationError{Field: "password", Message: "Password must be at most 64 characters"}
	}
	return nil
}

func (s *userService) mapUserRepoError(err error, id uint64, operation string) error {
	if errors.Is(err, repository.ErrNotFound) {
		return &domain.NotFoundError{EntityType: domain.EntityTypeUser, Id: id}
	}
	if errors.Is(err, repository.ErrConflict) {
		return &domain.ConflictError{Resource: "email", Message: "Email already registered"}
	}
	s.logger.Error().
		Err(err).
		Str("operation", operation).
		Uint64("id", id).
		Msg("user repository operation failed")
	return &domain.InternalServerError{Message: "User operation failed"}
}

func toUserResponse(user *domain.User) *domain.UserResponse {
	return &domain.UserResponse{
		Id:        domain.Id(user.Id),
		Email:     user.Email,
		AuthType:  user.AuthType,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}
