package helpers

func StrPtr(s string) *string {
	return &s
}

func IntPtr(i int) *int {
	return &i
}

func UintPtr(u uint) *uint {
	return &u
}

func BoolPtr(b bool) *bool {
	return &b
}
