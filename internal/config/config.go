package config

import (
	"fmt"

	"github.com/kelseyhightower/envconfig"
)

// Config holds the application configuration.
// Values are read from environment variables with the prefix "LOGSERVICE".
type Config struct {
	Environment string `envconfig:"APP_ENV" default:"development"`
	HTTPPort    int    `envconfig:"HTTP_PORT" default:"8080"`
	GRPCPort    int    `envconfig:"GRPC_PORT" default:"9090"`
	DatabaseURL string `envconfig:"DATABASE_URL" default:"postgresql://postgres:erfan0923@localhost:5432/postgres?sslmode=disable"`
	WorkerCount int    `envconfig:"WORKER_COUNT" default:"5"`
}

// LoadFromEnv processes environment variables and returns a Config struct.
func LoadFromEnv() (*Config, error) {
	var cfg Config
	if err := envconfig.Process("logservice", &cfg); err != nil {
		return nil, fmt.Errorf("failed to load configuration: %w", err)
	}
	return &cfg, nil
}
