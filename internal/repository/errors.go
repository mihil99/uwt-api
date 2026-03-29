// Package repository defines shared repository-level errors and interfaces.
package repository

import "errors"

var (
	// ErrNotFound indicates the requested record was not found.
	ErrNotFound = errors.New("record not found")

	// ErrConflict indicates a unique constraint violation (duplicate record).
	ErrConflict = errors.New("record already exists")

	// ErrDatabase indicates a general database operation error.
	ErrDatabase = errors.New("database operation failed")

	// ErrForbidden indicates the record exists but is not owned by the caller.
	ErrForbidden = errors.New("operation forbidden")
)
