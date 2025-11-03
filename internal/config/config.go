package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/nats-io/jsm.go/natscontext"
)

// Config holds all configuration for the application
type Config struct {
	// NATS Configuration
	NATSUrl      string
	NATSCreds    string
	NATSUsername string
	NATSPassword string
	NATSToken    string
	NATSNKey     string
	NATSJWT      string
	NATSSeed     string

	// Database Configuration
	DBPath string

	// Health Check Configuration
	HealthPort int

	// Logging
	Verbose bool

	// Context (internal flag)
	useContext bool
}

// CLIFlags represents command-line flag values
type CLIFlags struct {
	NATSUrl    *string
	Creds      *string
	NKey       *string
	Username   *string
	Password   *string
	Token      *string
	DBPath     *string
	HealthPort *int
	Verbose    *bool
	UseContext bool
}

// Load reads configuration from environment variables
func Load() (*Config, error) {
	return LoadWithCLI(CLIFlags{UseContext: true})
}

// LoadWithCLI reads configuration with CLI flags having highest priority
// Priority: CLI flags → NATS context (if enabled) → env vars → defaults
func LoadWithCLI(flags CLIFlags) (*Config, error) {
	cfg := &Config{
		useContext: flags.UseContext,
	}

	// Try to load from NATS context if enabled and no explicit connection flags provided
	var ctxConfig *natscontext.Context
	if flags.UseContext && flags.NATSUrl == nil && flags.Creds == nil && flags.NKey == nil {
		if ctx, err := loadNATSContext(); err == nil {
			ctxConfig = ctx
		}
		// If context fails to load, we'll fall back to env vars/defaults
	}

	// NATS URL: CLI flag → context → env → default
	cfg.NATSUrl = resolveString(flags.NATSUrl, func() string {
		if ctxConfig != nil {
			return ctxConfig.ServerURL()
		}
		return ""
	}, "NATS_URL", "nats://localhost:4222")

	// Credentials: CLI flag → context → env
	cfg.NATSCreds = resolveString(flags.Creds, func() string {
		if ctxConfig != nil {
			return ctxConfig.Creds()
		}
		return ""
	}, "NATS_CREDS", "")

	// NKey: CLI flag → context → env
	cfg.NATSNKey = resolveString(flags.NKey, func() string {
		if ctxConfig != nil {
			return ctxConfig.NKey()
		}
		return ""
	}, "NATS_NKEY", "")

	// Username/Password: CLI flags → env
	cfg.NATSUsername = resolveString(flags.Username, nil, "NATS_USERNAME", "")
	cfg.NATSPassword = resolveString(flags.Password, nil, "NATS_PASSWORD", "")

	// Token: CLI flag → env
	cfg.NATSToken = resolveString(flags.Token, nil, "NATS_TOKEN", "")

	// JWT/Seed from env only (not commonly used via CLI)
	cfg.NATSJWT = os.Getenv("NATS_JWT")
	cfg.NATSSeed = os.Getenv("NATS_SEED")

	// Database path: CLI flag → env → default
	cfg.DBPath = resolveString(flags.DBPath, nil, "DB_PATH", "./data/clog.db")

	// Health port: CLI flag → env → default
	cfg.HealthPort = resolveInt(flags.HealthPort, "HEALTH_PORT", 7070)

	// Verbose: CLI flag → env → default
	cfg.Verbose = resolveBool(flags.Verbose, "VERBOSE", false)

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// loadNATSContext loads the current NATS context
func loadNATSContext() (*natscontext.Context, error) {
	// Get the currently selected context name
	contextName := natscontext.SelectedContext()
	if contextName == "" {
		return nil, fmt.Errorf("no NATS context selected")
	}

	// Load the context
	ctx, err := natscontext.New(contextName, true)
	if err != nil {
		return nil, fmt.Errorf("failed to load NATS context %q: %w", contextName, err)
	}
	return ctx, nil
}

// resolveString resolves a string value with priority: flag → context → env → default
func resolveString(flagValue *string, contextFn func() string, envKey, defaultValue string) string {
	// Highest priority: explicit CLI flag
	if flagValue != nil && *flagValue != "" {
		return *flagValue
	}

	// Second priority: NATS context
	if contextFn != nil {
		if ctxValue := contextFn(); ctxValue != "" {
			return ctxValue
		}
	}

	// Third priority: environment variable
	if envValue := os.Getenv(envKey); envValue != "" {
		return envValue
	}

	// Lowest priority: default
	return defaultValue
}

// resolveInt resolves an integer value with priority: flag → env → default
func resolveInt(flagValue *int, envKey string, defaultValue int) int {
	if flagValue != nil {
		return *flagValue
	}
	return getEnvAsIntOrDefault(envKey, defaultValue)
}

// resolveBool resolves a boolean value with priority: flag → env → default
func resolveBool(flagValue *bool, envKey string, defaultValue bool) bool {
	if flagValue != nil {
		return *flagValue
	}
	return getEnvAsBoolOrDefault(envKey, defaultValue)
}

// Validate ensures the configuration is valid
func (c *Config) Validate() error {
	if c.NATSUrl == "" {
		return fmt.Errorf("NATS URL cannot be empty (use --nats-url, NATS_URL env, or configure NATS context)")
	}
	if c.DBPath == "" {
		return fmt.Errorf("DB_PATH cannot be empty")
	}
	if c.HealthPort < 1 || c.HealthPort > 65535 {
		return fmt.Errorf("HEALTH_PORT must be between 1 and 65535")
	}
	return nil
}

// getEnvAsIntOrDefault retrieves an environment variable as an integer or returns a default value
func getEnvAsIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

// getEnvAsBoolOrDefault retrieves an environment variable as a boolean or returns a default value
func getEnvAsBoolOrDefault(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolVal, err := strconv.ParseBool(value); err == nil {
			return boolVal
		}
	}
	return defaultValue
}
