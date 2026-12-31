package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Environment       string
	HTTPAddr          string
	DatabaseURL       string
	RegistryAPIToken  string
	MPIAPIToken       string
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
	LogLevel          slog.Level
}

func Load() (Config, error) {
	cfg := Config{
		Environment: "development", HTTPAddr: ":8080",
		DatabaseURL: "postgres://y_nhie:local-development-only@127.0.0.1:5432/y_nhie?sslmode=disable",
		ReadTimeout: 5 * time.Second, ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second,
		ShutdownTimeout: 10 * time.Second, LogLevel: slog.LevelInfo,
	}
	cfg.Environment = stringValue("APP_ENV", cfg.Environment)
	cfg.HTTPAddr = stringValue("HTTP_ADDR", cfg.HTTPAddr)
	cfg.DatabaseURL = stringValue("DATABASE_URL", cfg.DatabaseURL)
	cfg.RegistryAPIToken = stringValue("REGISTRY_API_TOKEN", "")
	cfg.MPIAPIToken = stringValue("MPI_API_TOKEN", "")
	var err error
	if cfg.ReadTimeout, err = durationValue("HTTP_READ_TIMEOUT", cfg.ReadTimeout); err != nil {
		return Config{}, err
	}
	if cfg.ReadHeaderTimeout, err = durationValue("HTTP_READ_HEADER_TIMEOUT", cfg.ReadHeaderTimeout); err != nil {
		return Config{}, err
	}
	if cfg.WriteTimeout, err = durationValue("HTTP_WRITE_TIMEOUT", cfg.WriteTimeout); err != nil {
		return Config{}, err
	}
	if cfg.IdleTimeout, err = durationValue("HTTP_IDLE_TIMEOUT", cfg.IdleTimeout); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = durationValue("HTTP_SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout); err != nil {
		return Config{}, err
	}
	if cfg.LogLevel, err = logLevelValue("LOG_LEVEL", cfg.LogLevel); err != nil {
		return Config{}, err
	}
	if cfg.HTTPAddr == "" {
		return Config{}, fmt.Errorf("HTTP_ADDR must not be empty")
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL must not be empty")
	}
	if cfg.Environment == "production" {
		if cfg.DatabaseURL == "postgres://y_nhie:local-development-only@127.0.0.1:5432/y_nhie?sslmode=disable" {
			return Config{}, fmt.Errorf("DATABASE_URL must be explicitly configured in production")
		}
		if cfg.RegistryAPIToken == "" {
			return Config{}, fmt.Errorf("REGISTRY_API_TOKEN must be configured in production")
		}
		// MPI routes remain disabled (503) until MPI_API_TOKEN is configured.
	}
	if cfg.ReadHeaderTimeout <= 0 || cfg.ReadTimeout <= 0 || cfg.WriteTimeout <= 0 || cfg.IdleTimeout <= 0 || cfg.ShutdownTimeout <= 0 {
		return Config{}, fmt.Errorf("HTTP timeout values must be greater than zero")
	}
	return cfg, nil
}

func stringValue(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func durationValue(key string, fallback time.Duration) (time.Duration, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return parsed, nil
}

func logLevelValue(key string, fallback slog.Level) (slog.Level, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	switch value {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, fmt.Errorf("%s must be one of debug, info, warn, error (got %s)", key, strconv.Quote(value))
	}
}
