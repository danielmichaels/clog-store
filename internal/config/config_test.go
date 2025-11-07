package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	// Save original env vars
	originalNATSUrl := os.Getenv("NATS_URL")
	originalDBPath := os.Getenv("DB_PATH")
	originalHealthPort := os.Getenv("HEALTH_PORT")
	originalVerbose := os.Getenv("VERBOSE")
	defer func() {
		os.Setenv("NATS_URL", originalNATSUrl)
		os.Setenv("DB_PATH", originalDBPath)
		os.Setenv("HEALTH_PORT", originalHealthPort)
		os.Setenv("VERBOSE", originalVerbose)
	}()

	t.Run("default values", func(t *testing.T) {
		os.Unsetenv("NATS_URL")
		os.Unsetenv("DB_PATH")
		os.Unsetenv("HEALTH_PORT")
		os.Unsetenv("VERBOSE")

		// Use LoadWithCLI with UseContext: false to avoid loading from NATS context
		cfg, err := LoadWithCLI(CLIFlags{UseContext: false})
		if err != nil {
			t.Fatalf("Load() failed: %v", err)
		}

		if cfg.NATSUrl != "nats://localhost:4222" {
			t.Errorf("Expected default NATS_URL, got %s", cfg.NATSUrl)
		}
		if cfg.DBPath != "./data/clog.db" {
			t.Errorf("Expected default DB_PATH, got %s", cfg.DBPath)
		}
		if cfg.HealthPort != 7070 {
			t.Errorf("Expected default HEALTH_PORT 7070, got %d", cfg.HealthPort)
		}
		if cfg.Verbose != false {
			t.Errorf("Expected default VERBOSE false, got %v", cfg.Verbose)
		}
	})

	t.Run("custom values", func(t *testing.T) {
		os.Setenv("NATS_URL", "nats://custom:4222")
		os.Setenv("DB_PATH", "/tmp/test.db")
		os.Setenv("HEALTH_PORT", "9090")
		os.Setenv("VERBOSE", "true")

		// Use LoadWithCLI with UseContext: false to avoid loading from NATS context
		cfg, err := LoadWithCLI(CLIFlags{UseContext: false})
		if err != nil {
			t.Fatalf("Load() failed: %v", err)
		}

		if cfg.NATSUrl != "nats://custom:4222" {
			t.Errorf("Expected custom NATS_URL, got %s", cfg.NATSUrl)
		}
		if cfg.DBPath != "/tmp/test.db" {
			t.Errorf("Expected custom DB_PATH, got %s", cfg.DBPath)
		}
		if cfg.HealthPort != 9090 {
			t.Errorf("Expected custom HEALTH_PORT 9090, got %d", cfg.HealthPort)
		}
		if cfg.Verbose != true {
			t.Errorf("Expected VERBOSE true, got %v", cfg.Verbose)
		}
	})

	t.Run("authentication options", func(t *testing.T) {
		os.Setenv("NATS_USERNAME", "testuser")
		os.Setenv("NATS_PASSWORD", "testpass")
		defer func() {
			os.Unsetenv("NATS_USERNAME")
			os.Unsetenv("NATS_PASSWORD")
		}()

		// Use LoadWithCLI with UseContext: false to avoid loading from NATS context
		cfg, err := LoadWithCLI(CLIFlags{UseContext: false})
		if err != nil {
			t.Fatalf("Load() failed: %v", err)
		}

		if cfg.NATSUsername != "testuser" {
			t.Errorf("Expected NATS_USERNAME testuser, got %s", cfg.NATSUsername)
		}
		if cfg.NATSPassword != "testpass" {
			t.Errorf("Expected NATS_PASSWORD testpass, got %s", cfg.NATSPassword)
		}
	})
}

func TestValidate(t *testing.T) {
	t.Run("valid config", func(t *testing.T) {
		cfg := &Config{
			NATSUrl:    "nats://localhost:4222",
			DBPath:     "/data/clog.db",
			HealthPort: 8080,
		}

		if err := cfg.Validate(); err != nil {
			t.Errorf("Validate() failed for valid config: %v", err)
		}
	})

	t.Run("empty NATS URL", func(t *testing.T) {
		cfg := &Config{
			NATSUrl:    "",
			DBPath:     "/data/clog.db",
			HealthPort: 8080,
		}

		if err := cfg.Validate(); err == nil {
			t.Error("Expected error for empty NATS_URL")
		}
	})

	t.Run("empty DB path", func(t *testing.T) {
		cfg := &Config{
			NATSUrl:    "nats://localhost:4222",
			DBPath:     "",
			HealthPort: 8080,
		}

		if err := cfg.Validate(); err == nil {
			t.Error("Expected error for empty DB_PATH")
		}
	})

	t.Run("invalid health port", func(t *testing.T) {
		cfg := &Config{
			NATSUrl:    "nats://localhost:4222",
			DBPath:     "/data/clog.db",
			HealthPort: 0,
		}

		if err := cfg.Validate(); err == nil {
			t.Error("Expected error for invalid HEALTH_PORT")
		}
	})
}
