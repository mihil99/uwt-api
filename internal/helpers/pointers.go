// Package helpers provides utility functions for common operations.
package helpers

import "github.com/mihil99/uwt-api/internal/domain"

// StrPtr returns a pointer to the provided string value.
func StrPtr(s string) *string {
	return &s
}

// IntPtr returns a pointer to the provided int value.
func IntPtr(i int) *int {
	return &i
}

// Uint64Ptr returns a pointer to the provided uint64 value.
func Uint64Ptr(u uint64) *uint64 {
	return &u
}

// Uint32Ptr returns a pointer to the provided uint32 value.
func Uint32Ptr(u uint32) *uint32 {
	return &u
}

// UintPtr returns a pointer to the provided uint value.
func UintPtr(u uint) *uint {
	return &u
}

// IdPtr returns a pointer to the provided domain.Id value.
func IdPtr(id domain.Id) *domain.Id {
	return &id
}

// BoolPtr returns a pointer to the provided bool value.
func BoolPtr(b bool) *bool {
	return &b
}

// Uint64ToIdPtr converts a uint64 pointer to a domain.Id pointer.
// Returns nil if the input pointer is nil.
func Uint64ToIdPtr(val *uint64) *domain.Id {
	if val == nil {
		return nil
	}
	id := domain.Id(*val)
	return &id
}
