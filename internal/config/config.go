package config

import (
	"os"
	"time"
)

type Config struct {
	HTTPAddr       string
	DatabasePath   string
	SessionTTL     time.Duration
	WorkerInterval time.Duration
	LogLevel       string
}

func Load() Config {
	return Config{
		HTTPAddr:       env("HTTP_ADDR", ":8080"),
		DatabasePath:   env("DATABASE_PATH", "./lot-cooperative.db"),
		SessionTTL:     durationEnv("SESSION_TTL", 12*time.Hour),
		WorkerInterval: durationEnv("WORKER_INTERVAL", 2*time.Second),
		LogLevel:       env("LOG_LEVEL", "info"),
	}
}

func env(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func durationEnv(name string, fallback time.Duration) time.Duration {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	d, err := time.ParseDuration(value)
	if err != nil || d <= 0 {
		return fallback
	}
	return d
}
