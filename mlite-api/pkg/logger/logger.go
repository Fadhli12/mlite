package logger

import (
	"os"

	"github.com/rs/zerolog"
)

// New creates a zerolog.Logger with the given level and format.
// format="console" produces human-readable output; anything else produces JSON.
func New(level, format string) zerolog.Logger {
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		lvl = zerolog.InfoLevel
	}

	zerolog.SetGlobalLevel(lvl)

	if format == "console" {
		return zerolog.New(zerolog.ConsoleWriter{Out: os.Stderr}).
			With().
			Timestamp().
			Logger()
	}

	return zerolog.New(os.Stderr).With().Timestamp().Logger()
}
