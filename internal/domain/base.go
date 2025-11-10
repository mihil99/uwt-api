// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"fmt"
	"strconv"

	"github.com/mihil99/uwt-api/internal/platform/obfuscation"
)

// Id is a custom type for entity identifiers.
// Automatically obfuscates values when marshaling to JSON and deobfuscates when unmarshaling.
type Id uint64

// MarshalJSON implements json.Marshaler interface.
// Obfuscates the ID before encoding to JSON.
func (id *Id) MarshalJSON() ([]byte, error) {
	obfuscated := obfuscation.GetObfuscator().Obfuscate(uint64(*id))
	return fmt.Appendf(nil, `%d`, obfuscated), nil
}

// UnmarshalJSON implements json.Unmarshaler interface.
// Deobfuscates the ID after decoding from JSON.
func (id *Id) UnmarshalJSON(data []byte) error {
	str := string(data)
	decoded, err := strconv.ParseUint(str, 10, 64)
	if err != nil {
		return err
	}
	deobfuscated := obfuscation.GetObfuscator().Deobfuscate(decoded)
	*id = Id(deobfuscated)
	return nil
}

// UnmarshalParam implements parameter unmarshaling for URI parameters.
// Deobfuscates the ID from URL path parameters.
func (id *Id) UnmarshalParam(param string) error {
	decoded, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		return err
	}
	deobfuscated := obfuscation.GetObfuscator().Deobfuscate(decoded)
	*id = Id(deobfuscated)
	return nil
}
