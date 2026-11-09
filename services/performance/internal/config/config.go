package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const (
	defaultPort             = 8080
	defaultPlayerServiceURL = "http://player:8080"
	defaultMatchServiceURL  = "http://match:8080"
)

// Config contains the runtime settings for the Performance service.
type Config struct {
	ServiceName      string
	Port             int
	DatabaseURL      string
	PlayerServiceURL string
	MatchServiceURL  string
}

// Load reads configuration from the environment and validates it.
func Load() (Config, error) {
	cfg := Config{
		ServiceName:      envOrDefault("SERVICE_NAME", "performance"),
		Port:             defaultPort,
		PlayerServiceURL: envOrDefault("PLAYER_SERVICE_URL", defaultPlayerServiceURL),
		MatchServiceURL:  envOrDefault("MATCH_SERVICE_URL", defaultMatchServiceURL),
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
