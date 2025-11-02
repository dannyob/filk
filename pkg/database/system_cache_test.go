package database

import (
	"encoding/json"
	"testing"
	"time"
)

func TestSaveMinersCache(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	miners := []string{"f01234", "f05678", "f09012"}

	err = SaveMinersCache(db, miners)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify saved
	var value string
	err = db.QueryRow(`
		SELECT value FROM system_cache WHERE key = 'active_miners_list'
	`).Scan(&value)
	if err != nil {
		t.Fatalf("failed to query cache: %v", err)
	}

	var saved []string
	err = json.Unmarshal([]byte(value), &saved)
	if err != nil {
		t.Fatalf("failed to unmarshal miners: %v", err)
	}

	if len(saved) != len(miners) {
		t.Errorf("expected %d miners, got %d", len(miners), len(saved))
	}

	for i, miner := range miners {
		if saved[i] != miner {
			t.Errorf("expected miner %d to be %s, got %s", i, miner, saved[i])
		}
	}
}

func TestLoadMinersCache(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Save first
	miners := []string{"f01234", "f05678"}
	err = SaveMinersCache(db, miners)
	if err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	// Load
	loaded, timestamp, err := LoadMinersCache(db)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(loaded) != len(miners) {
		t.Errorf("expected %d miners, got %d", len(miners), len(loaded))
	}

	for i, miner := range miners {
		if loaded[i] != miner {
			t.Errorf("expected miner %d to be %s, got %s", i, miner, loaded[i])
		}
	}

	if time.Since(timestamp) > 5*time.Second {
		t.Error("timestamp should be recent (within 5 seconds)")
	}
}

func TestLoadMinersCache_NotFound(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	loaded, timestamp, err := LoadMinersCache(db)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if loaded != nil {
		t.Error("expected nil when cache not found")
	}

	if !timestamp.IsZero() {
		t.Error("expected zero timestamp when cache not found")
	}
}

func TestLoadMinersCache_CheckStale(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Save
	err = SaveMinersCache(db, []string{"f01234"})
	if err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	// Load
	_, timestamp, err := LoadMinersCache(db)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Check if stale (>30min)
	isStale := time.Since(timestamp) > 30*time.Minute
	if isStale {
		t.Error("cache should be fresh (not stale)")
	}
}
