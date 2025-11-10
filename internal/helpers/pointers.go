// Package helpers provides utility functions for common operations.
package helpers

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

// BoolPtr returns a pointer to the provided bool value.
func BoolPtr(b bool) *bool {
	return &b
}
