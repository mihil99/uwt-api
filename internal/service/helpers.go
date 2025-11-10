// Package service provides business logic layer implementations.
package service

import (
	"context"

	"github.com/mihil99/uwt-api/internal/domain"
)

// getUserIdFromContext extracts the user ID from the request context.
// Returns nil if no user ID is present in the context.
func getUserIdFromContext(ctx context.Context) *domain.Id {
	// Placeholder implementation
	return nil
}
