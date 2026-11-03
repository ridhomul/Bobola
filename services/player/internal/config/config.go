package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	defaultPort            = 8080
	defaultProfilePhotoDir = "data/profile-photos"
)

// Config contains the runtime settings for a service.
type Config struct {
	ServiceName     string
	Port            int
	DatabaseURL     string
	ProfilePhotoDir string
}

// Load reads configuration from the environment and validates it.
func Load() (Config, error) {
	cfg := Config{
		ServiceName:     envOrDefault("SERVICE_NAME", "player"),
		Port:            defaultPort,
		ProfilePhotoDir: envOrDefault("PROFILE_PHOTO_DIR", defaultProfilePhotoDir),
	}

	if rawPort := os.Getenv("PORT"); rawPort != "" {
		port, err := strconv.Atoi(rawPort)
		if err != nil || port < 1 || port > 65535 {
			return Config{}, fmt.Errorf("invalid PORT %q: must be between 1 and 65535", rawPort)
		}
		cfg.Port = port
	}

	cfg.DatabaseURL = os.Getenv("DATABASE_URL")
	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
