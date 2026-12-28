package config

import (
	"errors"
	"testing"
)

const testDatabaseURL = "postgres://localhost/test"

func TestLoadPort(t *testing.T) {
	tests := []struct {
		name     string
		port     string
		wantPort int
		wantErr  bool
	}{
		{name: "empty uses default", port: "", wantPort: 8080},
		{name: "valid port", port: "3000", wantPort: 3000},
		{name: "lowest valid port", port: "1", wantPort: 1},
		{name: "highest valid port", port: "65535", wantPort: 65535},
		{name: "below range", port: "0", wantErr: true},
		{name: "above range", port: "65536", wantErr: true},
		{name: "not a number", port: "abc", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("PORT", tt.port)
			t.Setenv("DATABASE_URL", testDatabaseURL)

			cfg, err := Load()

			if (err != nil) != tt.wantErr {
				t.Fatalf("Load() error = %v, wantErr %v", err, tt.wantErr)
			}
			if cfg.Port != tt.wantPort {
				t.Errorf("Port = %d, want %d", cfg.Port, tt.wantPort)
			}
		})
	}
}

func TestLoadDatabaseURL(t *testing.T) {
	t.Setenv("PORT", "")

	t.Setenv("DATABASE_URL", testDatabaseURL)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.DatabaseURL != testDatabaseURL {
		t.Errorf("DatabaseURL = %q, want %q", cfg.DatabaseURL, testDatabaseURL)
	}

	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); !errors.Is(err, ErrMissingDatabaseURL) {
		t.Errorf("Load() error = %v, want %v", err, ErrMissingDatabaseURL)
	}
}
