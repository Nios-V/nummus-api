// Package config reads the service configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

const defaultPort = 8080

// ErrMissingDatabaseURL means DATABASE_URL is not set. It has no default, so
// the service never connects to the wrong database by accident.
var ErrMissingDatabaseURL = errors.New("DATABASE_URL is required")

// Config holds the settings the API needs to start.
type Config struct {
	Port        int
	DatabaseURL string
}

// Load reads the configuration and fails if a value is invalid, so a bad
// setting stops the service at startup instead of failing later.
func Load() (Config, error) {
	port, err := loadPort()
	if err != nil {
		return Config{}, err
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, ErrMissingDatabaseURL
	}

	return Config{Port: port, DatabaseURL: databaseURL}, nil
}

func loadPort() (int, error) {
	raw := os.Getenv("PORT")
	if raw == "" {
		return defaultPort, nil
	}

	port, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("parse PORT: %w", err)
	}
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("PORT out of range: %d", port)
	}
	return port, nil
}
