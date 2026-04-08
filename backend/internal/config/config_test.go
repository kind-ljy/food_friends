package config

import (
	"os"
	"testing"
)

func TestLoadDefaultConfig(t *testing.T) {
	cfg := Load()

	if cfg.Server.Port != 8080 {
		t.Errorf("expected default port 8080, got %d", cfg.Server.Port)
	}
	if cfg.Server.Mode != "debug" {
		t.Errorf("expected default mode debug, got %s", cfg.Server.Mode)
	}
	if cfg.Database.Host != "localhost" {
		t.Errorf("expected default db host localhost, got %s", cfg.Database.Host)
	}
	if cfg.JWT.ExpireHour != 72 {
		t.Errorf("expected default jwt expire 72h, got %d", cfg.JWT.ExpireHour)
	}
}

func TestLoadConfigFromEnv(t *testing.T) {
	os.Setenv("SERVER_PORT", "9090")
	os.Setenv("DB_HOST", "db.example.com")
	defer func() {
		os.Unsetenv("SERVER_PORT")
		os.Unsetenv("DB_HOST")
	}()

	cfg := Load()

	if cfg.Server.Port != 9090 {
		t.Errorf("expected port 9090 from env, got %d", cfg.Server.Port)
	}
	if cfg.Database.Host != "db.example.com" {
		t.Errorf("expected db host db.example.com from env, got %s", cfg.Database.Host)
	}
}

func TestDSN(t *testing.T) {
	cfg := Load()
	dsn := cfg.Database.DSN()

	if dsn == "" {
		t.Error("expected non-empty DSN")
	}
}
