package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadUsesJSONDatabaseConfig(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	envPath := filepath.Join(dir, ".env")

	writeFile(t, configPath, `{
  "database": {
    "host": "localhost",
    "port": 5432,
    "name": "CPlus5",
    "user": "CPlus5",
    "password": "masterkey",
    "sslMode": "disable"
  }
}`)
	writeFile(t, envPath, "DATABASE_URL=postgres://old:old@localhost:5432/old?sslmode=disable\n")

	t.Setenv("CONFIG_JSON_PATH", configPath)
	t.Setenv("DATABASE_URL", "")

	cfg, err := Load(envPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := "postgres://CPlus5:masterkey@localhost:5432/CPlus5?sslmode=disable"
	if cfg.DatabaseURL != want {
		t.Fatalf("DatabaseURL = %q, want %q", cfg.DatabaseURL, want)
	}
}

func TestLoadFallsBackToDatabaseURLWithoutJSON(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	writeFile(t, envPath, "DATABASE_URL=postgres://fallback:fallback@localhost:5432/fallback?sslmode=disable\n")

	t.Setenv("CONFIG_JSON_PATH", filepath.Join(dir, "missing.json"))
	t.Setenv("DATABASE_URL", "")

	cfg, err := Load(envPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	want := "postgres://fallback:fallback@localhost:5432/fallback?sslmode=disable"
	if cfg.DatabaseURL != want {
		t.Fatalf("DatabaseURL = %q, want %q", cfg.DatabaseURL, want)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("os.WriteFile(%q) error = %v", path, err)
	}
}
