package handler_test

import (
	"log"
	"os"
	"testing"

	"github.com/mihil99/uwt-api/internal/platform/obfuscation"
)

// TestMain runs before all tests and initializes the obfuscator
func TestMain(m *testing.M) {
	// Initialize obfuscator with test values
	// Using simple prime and xor values for testing
	if err := obfuscation.InitObfuscator(1580030173, 59260789); err != nil {
		log.Fatalf("Failed to initialize obfuscator: %v", err)
	}

	// Run all tests
	exitCode := m.Run()

	os.Exit(exitCode)
}
