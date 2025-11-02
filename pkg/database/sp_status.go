package database

import (
	"database/sql"
	"fmt"
	"time"
)

// MarkSPInUse marks an SP as in_use (claimed for deal attempt)
func MarkSPInUse(db *sql.DB, providerID string) error {
	_, err := db.Exec(`
		UPDATE sp_pool
		SET status = 'in_use', last_used = ?
		WHERE provider_id = ?
	`, time.Now(), providerID)

	if err != nil {
		return fmt.Errorf("failed to mark SP in_use: %w", err)
	}

	return nil
}

// MarkSPDealSuccess marks deal success (in_use → active)
func MarkSPDealSuccess(db *sql.DB, providerID string) error {
	now := time.Now()

	_, err := db.Exec(`
		UPDATE sp_pool
		SET status = 'active',
		    deal_attempts = deal_attempts + 1,
		    deal_successes = deal_successes + 1,
		    last_deal_timestamp = ?
		WHERE provider_id = ?
	`, now, providerID)

	if err != nil {
		return fmt.Errorf("failed to mark SP deal success: %w", err)
	}

	return nil
}

// MarkSPDealFailure marks deal failure with threshold logic
// Marks deal_failed if attempts >= 3 AND successes == 0
// Otherwise reverts to original status (candidate or active)
func MarkSPDealFailure(db *sql.DB, providerID string, errorMsg string) error {
	now := time.Now()

	// Get current state
	var attempts, successes int
	err := db.QueryRow(`
		SELECT deal_attempts, deal_successes
		FROM sp_pool WHERE provider_id = ?
	`, providerID).Scan(&attempts, &successes)

	if err != nil {
		return fmt.Errorf("failed to get SP state: %w", err)
	}

	// Increment attempts
	newAttempts := attempts + 1

	// Determine new status
	var newStatus string
	if newAttempts >= 3 && successes == 0 {
		newStatus = "deal_failed"
	} else {
		// Revert to original status based on whether we have successes
		if successes > 0 {
			newStatus = "active"
		} else {
			newStatus = "candidate"
		}
	}

	_, err = db.Exec(`
		UPDATE sp_pool
		SET status = ?,
		    deal_attempts = ?,
		    last_deal_timestamp = ?,
		    last_deal_error = ?
		WHERE provider_id = ?
	`, newStatus, newAttempts, now, errorMsg, providerID)

	if err != nil {
		return fmt.Errorf("failed to mark SP deal failure: %w", err)
	}

	return nil
}

// LogDeal logs a deal attempt to the deals table
func LogDeal(db *sql.DB, providerID, carFile, pieceCID string, success bool, errorMsg string) error {
	now := time.Now()

	_, err := db.Exec(`
		INSERT INTO deals (
			provider_id, car_file, piece_cid, attempted_at, success, error_message
		) VALUES (?, ?, ?, ?, ?, ?)
	`, providerID, carFile, pieceCID, now, success, errorMsg)

	if err != nil {
		return fmt.Errorf("failed to log deal: %w", err)
	}

	return nil
}
