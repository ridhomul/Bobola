package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	defaultPort             = 8080
	defaultPlayerServiceURL = "http://player:8080"
	defaultMatchServiceURL  = "http://match:8080"
)

// Config contains the runtime settings for the Performance service.
type Config struct {
	ServiceName          string
	Port                 int
	DatabaseURL          string
	ClerkIssuer          string
	ClerkJWKSURL         string
	ClerkParties         []string
	ClerkAudience        string
	InternalServiceToken string
	PlayerServiceURL     string
	MatchServiceURL      string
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

	cfg.ClerkIssuer = strings.TrimSpace(os.Getenv("CLERK_ISSUER"))
	cfg.ClerkJWKSURL = strings.TrimSpace(os.Getenv("CLERK_JWKS_URL"))
	cfg.ClerkAudience = strings.TrimSpace(os.Getenv("CLERK_AUDIENCE"))
	if cfg.ClerkIssuer == "" {
		return Config{}, errors.New("CLERK_ISSUER is required")
	}
	if cfg.ClerkJWKSURL == "" {
		return Config{}, errors.New("CLERK_JWKS_URL is required")
	}
	cfg.ClerkParties = parseList(os.Getenv("CLERK_AUTHORIZED_PARTIES"))
	if len(cfg.ClerkParties) == 0 {
		return Config{}, errors.New("CLERK_AUTHORIZED_PARTIES is required")
	}

	cfg.InternalServiceToken = strings.TrimSpace(os.Getenv("INTERNAL_SERVICE_TOKEN"))
	if cfg.InternalServiceToken == "" {
		return Config{}, errors.New("INTERNAL_SERVICE_TOKEN is required")
	}

	return cfg, nil
}

func parseList(raw string) []string {
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value != "" {
			values = append(values, value)
		}
	}
	return values
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
