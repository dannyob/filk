package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// SaveMinersCache saves StateListMiners to cache
func SaveMinersCache(db *sql.DB, miners []string) error {
	data, err := json.Marshal(miners)
	if err != nil {
		return fmt.Errorf("failed to marshal miners: %w", err)
	}

	_, err = db.Exec(`
		INSERT OR REPLACE INTO system_cache (key, value, updated_at)
		VALUES ('active_miners_list', ?, CURRENT_TIMESTAMP)
	`, string(data))

	if err != nil {
		return fmt.Errorf("failed to save miners cache: %w", err)
	}

	return nil
}

// LoadMinersCache loads StateListMiners from cache
// Returns nil, zero time if not found
func LoadMinersCache(db *sql.DB) ([]string, time.Time, error) {
	var value string
	var updatedAt string

	err := db.QueryRow(`
		SELECT value, updated_at FROM system_cache
		WHERE key = 'active_miners_list'
	`).Scan(&value, &updatedAt)

	if err == sql.ErrNoRows {
		return nil, time.Time{}, nil
	}
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("failed to load miners cache: %w", err)
	}

	var miners []string
	if err := json.Unmarshal([]byte(value), &miners); err != nil {
		return nil, time.Time{}, fmt.Errorf("failed to unmarshal miners: %w", err)
	}

	timestamp, err := time.Parse(time.RFC3339, updatedAt)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("failed to parse timestamp: %w", err)
	}

	return miners, timestamp, nil
}
