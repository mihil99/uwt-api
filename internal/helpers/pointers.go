package helpers

import "github.com/mihil99/uwt-api/internal/domain"

func StrPtr(s string) *string {
	return &s
}

func IntPtr(i int) *int {
	return &i
}

func Uint64Ptr(u uint64) *uint64 {
	return &u
}

func Uint32Ptr(u uint32) *uint32 {
	return &u
}

func UintPtr(u uint) *uint {
	return &u
}

func IdPtr(id domain.Id) *domain.Id {
	return &id
}

func BoolPtr(b bool) *bool {
	return &b
}

func Uint64ToIdPtr(val *uint64) *domain.Id {
	if val == nil {
		return nil
	}
	id := domain.Id(*val)
	return &id
}
