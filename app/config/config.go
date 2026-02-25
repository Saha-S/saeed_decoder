// Package config loads environment-dependent application settings.
package config

import (
	"os"
	"strings"

	"my-go-project/internal/domain"
)

// Config contains runtime settings that may vary by environment.
type Config struct {
	DefaultMode domain.Mode
}

// Load reads configuration from environment variables and applies defaults.
func Load() Config {
	mode := domain.ModeDecode
	if strings.EqualFold(os.Getenv("ART_DECODER_DEFAULT_MODE"), string(domain.ModeEncode)) {
		mode = domain.ModeEncode
	}

	return Config{DefaultMode: mode}
}
