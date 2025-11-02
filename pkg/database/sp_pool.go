package database

import (
	"database/sql"
	"fmt"
)

// CountAvailableSPs counts candidate and active SPs under max price
func CountAvailableSPs(db *sql.DB, maxPrice float64) (int, error) {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM sp_pool
		WHERE status IN ('candidate', 'active')
		  AND last_crawl_price <= ?
	`, maxPrice).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("failed to count available SPs: %w", err)
	}

	return count, nil
}

// AddCandidateSP adds SP to pool as candidate (skips if already exists)
func AddCandidateSP(db *sql.DB, providerID string, price float64, protocols string) error {
	_, err := db.Exec(`
		INSERT OR IGNORE INTO sp_pool (
			provider_id, status, added_at, last_crawl_price, last_crawl_protocols
		) VALUES (?, 'candidate', CURRENT_TIMESTAMP, ?, ?)
	`, providerID, price, protocols)

	if err != nil {
		return fmt.Errorf("failed to add candidate SP: %w", err)
	}

	return nil
}

// GetAvailableSPs returns up to n available SPs (active preferred, then random candidates)
func GetAvailableSPs(db *sql.DB, n int, maxPrice float64) ([]string, error) {
	rows, err := db.Query(`
		SELECT provider_id FROM sp_pool
		WHERE status IN ('candidate', 'active')
		  AND last_crawl_price <= ?
		ORDER BY
		  CASE status WHEN 'active' THEN 0 ELSE 1 END,
		  RANDOM()
		LIMIT ?
	`, maxPrice, n)

	if err != nil {
		return nil, fmt.Errorf("failed to get available SPs: %w", err)
	}
	defer rows.Close()

	var sps []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to scan SP ID: %w", err)
		}
		sps = append(sps, id)
	}

	return sps, rows.Err()
}
