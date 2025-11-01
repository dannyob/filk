package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig_FromFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	// Write test config
	content := `
[singularity]
database = "/test/path/singularity.db"
api_url = "http://localhost:9090"

[lotus]
api = "https://api.node.glif.io/rpc/v1"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.Singularity.Database != "/test/path/singularity.db" {
		t.Errorf("expected database=/test/path/singularity.db, got %s", cfg.Singularity.Database)
	}

	if cfg.Singularity.APIURL != "http://localhost:9090" {
		t.Errorf("expected api_url=http://localhost:9090, got %s", cfg.Singularity.APIURL)
	}
}

func TestLoadConfig_Defaults(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	// Write minimal config
	content := `
[singularity]
database = "/test/singularity.db"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Check defaults
	if cfg.Singularity.APIURL != "http://localhost:9090" {
		t.Errorf("expected default api_url, got %s", cfg.Singularity.APIURL)
	}

	if cfg.Lotus.API != "https://api.node.glif.io/rpc/v1" {
		t.Errorf("expected default lotus api, got %s", cfg.Lotus.API)
	}

	if cfg.Crawler.MinProviders != 10 {
		t.Errorf("expected default min_providers=10, got %d", cfg.Crawler.MinProviders)
	}
}

func TestLoadConfig_MissingFile(t *testing.T) {
	// Load config from non-existent file should succeed with defaults
	cfg, err := LoadConfig("/nonexistent/path/config.toml")
	if err != nil {
		t.Fatalf("expected no error for missing file, got %v", err)
	}

	// Verify defaults are applied
	if cfg.Singularity.APIURL != "http://localhost:9090" {
		t.Errorf("expected default api_url, got %s", cfg.Singularity.APIURL)
	}

	if cfg.Singularity.Database == "" {
		t.Error("expected database default to be set")
	}

	if !strings.Contains(cfg.Singularity.Database, ".filtools") {
		t.Errorf("expected database path to contain .filtools, got %s", cfg.Singularity.Database)
	}

	if cfg.Lotus.API != "https://api.node.glif.io/rpc/v1" {
		t.Errorf("expected default lotus api, got %s", cfg.Lotus.API)
	}
}

func TestLoadConfig_InvalidTOML(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	// Write invalid TOML
	if err := os.WriteFile(configPath, []byte("invalid [[["), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := LoadConfig(configPath)
	if err == nil {
		t.Error("expected error for invalid TOML")
	}

	if !strings.Contains(err.Error(), "failed to parse config") {
		t.Errorf("expected parse error message, got %v", err)
	}
}

func TestDefaultConfigPath(t *testing.T) {
	path, err := DefaultConfigPath()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if !strings.Contains(path, ".filtools") {
		t.Errorf("expected path to contain .filtools, got %s", path)
	}

	if !strings.HasSuffix(path, "config.toml") {
		t.Errorf("expected path to end with config.toml, got %s", path)
	}
}
