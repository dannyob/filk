package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config represents the complete FilTools configuration
type Config struct {
	Singularity SingularityConfig
	Lotus       LotusConfig
	Crawler     CrawlerConfig
	Retrieval   RetrievalConfig
	Deal        DealConfig
}

// SingularityConfig contains settings for Singularity API integration
type SingularityConfig struct {
	Database   string `toml:"database"`
	APIURL     string `toml:"api_url"`
	APITimeout int    `toml:"api_timeout_seconds"`
}

// LotusConfig contains settings for Lotus API connection
type LotusConfig struct {
	API     string `toml:"api"`
	Token   string `toml:"token"`
	Timeout int    `toml:"timeout_seconds"`
}

// CrawlerConfig contains settings for provider discovery and filtering
type CrawlerConfig struct {
	MinProviders           int     `toml:"min_providers"`
	MaxAskPricePerGibEpoch float64 `toml:"max_ask_price_per_gib_epoch"`
	PieceSizeMin           int64   `toml:"piece_size_min"`
	PieceSizeMax           int64   `toml:"piece_size_max"`
}

// RetrievalConfig contains settings for retrieval checks
type RetrievalConfig struct {
	SampleSize         int     `toml:"sample_size"`
	TimeoutSeconds     int     `toml:"timeout_seconds"`
	MinSuccessRate     float64 `toml:"min_success_rate"`
	CheckLookbackHours int     `toml:"check_lookback_hours"`
}

// DealConfig contains default settings for deal creation
type DealConfig struct {
	DefaultCount    int    `toml:"default_count"`
	MinHealthy      int    `toml:"min_healthy"`
	DefaultDuration string `toml:"default_duration"`
	DefaultVerified bool   `toml:"default_verified"`
}

// LoadConfig loads configuration from file with defaults
func LoadConfig(path string) (*Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	cfg := &Config{
		Singularity: SingularityConfig{
			Database:   filepath.Join(home, ".filtools", "filtools.db"),
			APIURL:     "http://localhost:9090",
			APITimeout: 30,
		},
		Lotus: LotusConfig{
			API:     "https://api.node.glif.io/rpc/v1",
			Timeout: 60,
		},
		Crawler: CrawlerConfig{
			MinProviders:           10,
			MaxAskPricePerGibEpoch: 0.0000001,
			PieceSizeMin:           34359738368, // 32 GiB - standard Filecoin sector size
			PieceSizeMax:           34359738368, // 32 GiB - currently only support one size
		},
		Retrieval: RetrievalConfig{
			SampleSize:         5,
			TimeoutSeconds:     60,
			MinSuccessRate:     0.8,
			CheckLookbackHours: 24,
		},
		Deal: DealConfig{
			DefaultCount:    3,
			MinHealthy:      2,
			DefaultDuration: "180d",
			DefaultVerified: false,
		},
	}

	// Try to load file, but don't fail if it doesn't exist
	if _, err := os.Stat(path); err == nil {
		if _, err := toml.DecodeFile(path, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config: %w", err)
		}
	}

	return cfg, nil
}

// DefaultConfigPath returns the default config file location
func DefaultConfigPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, ".filtools", "config.toml"), nil
}
