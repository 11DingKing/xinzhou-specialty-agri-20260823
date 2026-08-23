package config_test

import (
	"github.com/11DingKing/xinzhou-specialty-agri-20260823/internal/config"
	"os"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	for _, key := range []string{"HTTP_ADDR", "DATABASE_PATH", "SESSION_TTL", "WORKER_INTERVAL", "LOG_LEVEL"} {
		_ = os.Unsetenv(key)
	}
	cfg := config.Load()
	if cfg.HTTPAddr != ":8080" || cfg.DatabasePath == "" || cfg.SessionTTL <= 0 || cfg.WorkerInterval <= 0 {
		t.Fatalf("cfg=%+v", cfg)
	}
}
func TestLoadOverridesAndValidation(t *testing.T) {
	_ = os.Setenv("HTTP_ADDR", "127.0.0.1:9000")
	_ = os.Setenv("SESSION_TTL", "2h")
	_ = os.Setenv("WORKER_INTERVAL", "250ms")
	defer os.Unsetenv("HTTP_ADDR")
	defer os.Unsetenv("SESSION_TTL")
	defer os.Unsetenv("WORKER_INTERVAL")
	cfg := config.Load()
	if cfg.HTTPAddr != "127.0.0.1:9000" || cfg.SessionTTL != 2*time.Hour || cfg.WorkerInterval != 250*time.Millisecond {
		t.Fatalf("cfg=%+v", cfg)
	}
	if err := config.Validate(cfg); err != nil {
		t.Fatal(err)
	}
	if !config.IsProduction(config.Config{HTTPAddr: "0.0.0.0:80", DatabasePath: "/data/cooperative.db"}) {
		t.Fatal("production config not detected")
	}
}
