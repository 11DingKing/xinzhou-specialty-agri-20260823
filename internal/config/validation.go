package config

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"
)

func Validate(c Config) error {
	if c.HTTPAddr == "" {
		return fmt.Errorf("HTTP_ADDR is empty")
	}
	if _, _, err := net.SplitHostPort(c.HTTPAddr); err != nil && c.HTTPAddr != "" {
		return fmt.Errorf("invalid HTTP_ADDR: %w", err)
	}
	if c.DatabasePath == "" {
		return fmt.Errorf("DATABASE_PATH is empty")
	}
	if c.SessionTTL < time.Minute {
		return fmt.Errorf("session ttl is too short")
	}
	return nil
}
func EnsureDatabaseDirectory(path string) error {
	if path == ":memory:" {
		return nil
	}
	dir := filepath.Dir(path)
	return os.MkdirAll(dir, 0o755)
}
