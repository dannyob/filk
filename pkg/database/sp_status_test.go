package database

import (
	"database/sql"
	"testing"
)

func TestMarkSPInUse(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Add candidate
	err = AddCandidateSP(db, "f01234", 0.00000005, `["http"]`)
	if err != nil {
		t.Fatalf("failed to add candidate: %v", err)
	}

	// Mark in use
	err = MarkSPInUse(db, "f01234")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}

	// Verify status changed
	var status string
	err = db.QueryRow(`
		SELECT status FROM sp_pool WHERE provider_id = 'f01234'
	`).Scan(&status)
	if err != nil {
		t.Fatalf("failed to query status: %v", err)
	}

	if status != "in_use" {
		t.Errorf("expected status='in_use', got %s", status)
	}
}

func TestMarkSPDealSuccess(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Setup: candidate -> in_use
	err = AddCandidateSP(db, "f01234", 0.00000005, `["http"]`)
	if err != nil {
		t.Fatalf("failed to add candidate: %v", err)
	}
	err = MarkSPInUse(db, "f01234")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}

	// Mark success
	err = MarkSPDealSuccess(db, "f01234")
	if err != nil {
		t.Fatalf("failed to mark success: %v", err)
	}

	// Verify status = active, counters incremented
	var status string
	var attempts, successes int
	err = db.QueryRow(`
		SELECT status, deal_attempts, deal_successes
		FROM sp_pool WHERE provider_id = 'f01234'
	`).Scan(&status, &attempts, &successes)
	if err != nil {
		t.Fatalf("failed to query: %v", err)
	}

	if status != "active" {
		t.Errorf("expected status='active', got %s", status)
	}
	if attempts != 1 {
		t.Errorf("expected deal_attempts=1, got %d", attempts)
	}
	if successes != 1 {
		t.Errorf("expected deal_successes=1, got %d", successes)
	}
}

func TestMarkSPDealFailure_UnderThreshold(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Setup
	err = AddCandidateSP(db, "f01234", 0.00000005, `["http"]`)
	if err != nil {
		t.Fatalf("failed to add candidate: %v", err)
	}
	err = MarkSPInUse(db, "f01234")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}

	// First failure
	err = MarkSPDealFailure(db, "f01234", "connection timeout")
	if err != nil {
		t.Fatalf("failed to mark failure: %v", err)
	}

	// Should revert to candidate (not marked deal_failed yet)
	var status string
	var attempts, successes int
	var lastError string
	err = db.QueryRow(`
		SELECT status, deal_attempts, deal_successes, last_deal_error
		FROM sp_pool WHERE provider_id = 'f01234'
	`).Scan(&status, &attempts, &successes, &lastError)
	if err != nil {
		t.Fatalf("failed to query: %v", err)
	}

	if status != "candidate" {
		t.Errorf("expected status='candidate', got %s", status)
	}
	if attempts != 1 {
		t.Errorf("expected deal_attempts=1, got %d", attempts)
	}
	if successes != 0 {
		t.Errorf("expected deal_successes=0, got %d", successes)
	}
	if lastError != "connection timeout" {
		t.Errorf("expected last_deal_error='connection timeout', got %s", lastError)
	}
}

func TestMarkSPDealFailure_ReachesThreshold(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Setup
	err = AddCandidateSP(db, "f01234", 0.00000005, `["http"]`)
	if err != nil {
		t.Fatalf("failed to add candidate: %v", err)
	}

	// Fail 3 times
	for i := 0; i < 3; i++ {
		err = MarkSPInUse(db, "f01234")
		if err != nil {
			t.Fatalf("failed to mark in use: %v", err)
		}
		err = MarkSPDealFailure(db, "f01234", "error")
		if err != nil {
			t.Fatalf("failed to mark failure: %v", err)
		}
	}

	// Should be marked deal_failed after 3rd failure
	var status string
	var attempts int
	err = db.QueryRow(`
		SELECT status, deal_attempts
		FROM sp_pool WHERE provider_id = 'f01234'
	`).Scan(&status, &attempts)
	if err != nil {
		t.Fatalf("failed to query: %v", err)
	}

	if status != "deal_failed" {
		t.Errorf("expected status='deal_failed', got %s", status)
	}
	if attempts != 3 {
		t.Errorf("expected deal_attempts=3, got %d", attempts)
	}
}

func TestMarkSPDealFailure_AfterOneSuccess(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Setup with one success
	err = AddCandidateSP(db, "f01234", 0.00000005, `["http"]`)
	if err != nil {
		t.Fatalf("failed to add candidate: %v", err)
	}
	err = MarkSPInUse(db, "f01234")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}
	err = MarkSPDealSuccess(db, "f01234")
	if err != nil {
		t.Fatalf("failed to mark success: %v", err)
	}

	// Now fail 3 times
	for i := 0; i < 3; i++ {
		err = MarkSPInUse(db, "f01234")
		if err != nil {
			t.Fatalf("failed to mark in use: %v", err)
		}
		err = MarkSPDealFailure(db, "f01234", "error")
		if err != nil {
			t.Fatalf("failed to mark failure: %v", err)
		}
	}

	// Should stay active (has 1 success, threshold doesn't apply)
	var status string
	err = db.QueryRow(`
		SELECT status FROM sp_pool WHERE provider_id = 'f01234'
	`).Scan(&status)
	if err != nil {
		t.Fatalf("failed to query: %v", err)
	}

	if status != "active" {
		t.Errorf("expected status='active', got %s", status)
	}
}

func TestLogDeal(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Log success
	err = LogDeal(db, "f01234", "test.car", "baga123", true, "")
	if err != nil {
		t.Fatalf("failed to log deal: %v", err)
	}

	// Log failure
	err = LogDeal(db, "f05678", "test2.car", "baga456", false, "timeout")
	if err != nil {
		t.Fatalf("failed to log deal: %v", err)
	}

	// Verify logged
	rows, err := db.Query(`SELECT provider_id, success, error_message FROM deals ORDER BY id`)
	if err != nil {
		t.Fatalf("failed to query deals: %v", err)
	}
	defer rows.Close()

	type deal struct {
		provider string
		success  bool
		errMsg   sql.NullString
	}
	var deals []deal

	for rows.Next() {
		var d deal
		err := rows.Scan(&d.provider, &d.success, &d.errMsg)
		if err != nil {
			t.Fatalf("failed to scan row: %v", err)
		}
		deals = append(deals, d)
	}

	if len(deals) != 2 {
		t.Fatalf("expected 2 deals, got %d", len(deals))
	}

	if deals[0].provider != "f01234" {
		t.Errorf("expected first provider='f01234', got %s", deals[0].provider)
	}
	if !deals[0].success {
		t.Error("expected first deal to be successful")
	}
	if deals[1].provider != "f05678" {
		t.Errorf("expected second provider='f05678', got %s", deals[1].provider)
	}
	if deals[1].success {
		t.Error("expected second deal to fail")
	}
	if !deals[1].errMsg.Valid || deals[1].errMsg.String != "timeout" {
		t.Errorf("expected error_message='timeout', got %v", deals[1].errMsg)
	}
}
