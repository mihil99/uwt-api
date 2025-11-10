package obfuscation

import (
	"fmt"
	"math/big"
	"sync"

	"github.com/c2h5oh/hide"
)

var (
	obfuscator *Obfuscator
	once       sync.Once
	initError  error
)

// Obfuscator provides ID obfuscation and deobfuscation functionality.
type Obfuscator struct {
	hide *hide.Hide
}

// InitObfuscator initializes the global obfuscator with the provided prime and xor values.
// This must be called once during application startup before any obfuscation operations.
// Returns error if initialization fails or if called multiple times.
func InitObfuscator(prime, xor uint64) error {
	once.Do(func() {
		h := &hide.Hide{}
		if err := h.SetUint64(big.NewInt(int64(prime))); err != nil {
			initError = fmt.Errorf("failed to set prime: %w", err)
			return
		}
		if err := h.SetXor(big.NewInt(int64(xor))); err != nil {
			initError = fmt.Errorf("failed to set xor: %w", err)
			return
		}
		obfuscator = &Obfuscator{hide: h}
	})
	return initError
}

// GetObfuscator returns the global obfuscator instance.
// Panics if InitObfuscator has not been called successfully.
func GetObfuscator() *Obfuscator {
	if obfuscator == nil {
		panic("obfuscator not initialized: call InitObfuscator first")
	}
	return obfuscator
}

// Obfuscate converts a uint64 ID to its obfuscated form.
func (o *Obfuscator) Obfuscate(id uint64) uint64 {
	return o.hide.Uint64Obfuscate(id)
}

// Deobfuscate converts an obfuscated uint64 back to its original ID.
func (o *Obfuscator) Deobfuscate(obfuscated uint64) uint64 {
	return o.hide.Uint64Deobfuscate(obfuscated)
}
