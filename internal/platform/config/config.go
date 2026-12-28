package config

import (
	"fmt"
	"os"
	"strconv"
)

const defaultPort = 8080

type Config struct {
	Port int
}

func Load() (Config, error) {
	raw := os.Getenv("PORT")
	if raw == "" {
		return Config{Port: defaultPort}, nil
	}

	port, err := strconv.Atoi(raw)
	if err != nil {
		return Config{}, fmt.Errorf("parse PORT: %w", err)
	}
	if port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("PORT out of range: %d", port)
	}
	return Config{Port: port}, nil
}
