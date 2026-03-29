// Package logging provides zerolog logger constructors used by the application.
package logging

import (
	"io"
	"os"

	"github.com/rs/zerolog"
)

// New creates a default application logger that writes human-readable logs to stdout.
func New() *zerolog.Logger {
	output := zerolog.ConsoleWriter{Out: os.Stdout}
	return NewWithWriter(output)
}

// NewWithWriter creates a logger that writes to the provided destination.
func NewWithWriter(w io.Writer) *zerolog.Logger {
	logger := zerolog.New(w).
		With().
		Caller().
		Logger()

	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	return &logger
}

// NewDiscard creates a logger that discards all output.
func NewDiscard() *zerolog.Logger {
	return NewWithWriter(io.Discard)
}
