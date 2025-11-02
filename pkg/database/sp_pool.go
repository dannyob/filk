package database

import (
	"database/sql"
	"fmt"
	"strings"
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

// QuerySPsByStatus queries SPs by status list with priority ordering
// Statuses are checked in order (e.g., "active" before "candidate")
func QuerySPsByStatus(db *sql.DB, statuses []string, limit int) ([]string, error) {
	if len(statuses) == 0 {
		return nil, fmt.Errorf("no statuses provided")
	}

	// Build CASE statement for priority ordering
	caseStmt := "CASE status"
	for i, status := range statuses {
		caseStmt += fmt.Sprintf(" WHEN '%s' THEN %d", status, i)
	}
	caseStmt += " END"

	// Build IN clause
	placeholders := make([]string, len(statuses))
	args := make([]interface{}, len(statuses)+1)
	for i, status := range statuses {
		placeholders[i] = "?"
		args[i] = status
	}
	args[len(statuses)] = limit

	query := fmt.Sprintf(`
		SELECT provider_id FROM sp_pool
		WHERE status IN (%s)
		ORDER BY %s, RANDOM()
		LIMIT ?
	`, strings.Join(placeholders, ","), caseStmt)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query SPs by status: %w", err)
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
