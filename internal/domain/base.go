// Package domain defines core business entities, interfaces, and DTOs for the application.
package domain

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/mihil99/uwt-api/internal/platform/obfuscation"
)

var ErrInvalidID = errors.New("invalid id")

// Id is a custom type for entity identifiers.
// Automatically obfuscates values when marshaling to JSON and deobfuscates when unmarshaling.
type Id uint64

// MarshalJSON implements json.Marshaler interface.
// Obfuscates the ID before encoding to JSON.
func (id Id) MarshalJSON() ([]byte, error) {
	obfuscated := obfuscation.GetObfuscator().Obfuscate(uint64(id))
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
	deobfuscated, err := deobfuscateID(decoded)
	if err != nil {
		return err
	}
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
	deobfuscated, err := deobfuscateID(decoded)
	if err != nil {
		return err
	}
	*id = Id(deobfuscated)
	return nil
}

func deobfuscateID(encoded uint64) (deobfuscated uint64, err error) {
	if encoded == 0 {
		return 0, ErrInvalidID
	}

	defer func() {
		if recover() != nil {
			err = ErrInvalidID
		}
	}()

	deobfuscated = obfuscation.GetObfuscator().Deobfuscate(encoded)
	if deobfuscated == 0 {
		return 0, ErrInvalidID
	}
	return deobfuscated, nil
}
