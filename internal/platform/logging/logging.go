package logging

import (
	"os"

	"github.com/rs/zerolog"
)

func New() *zerolog.Logger {
	output := zerolog.ConsoleWriter{Out: os.Stdout}

	logger := zerolog.New(output).
		With().
		Caller().
		Logger()

	zerolog.SetGlobalLevel(zerolog.InfoLevel)
	return &logger
}
