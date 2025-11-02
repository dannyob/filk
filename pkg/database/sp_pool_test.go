package database

import (
	"testing"
)

func TestCountAvailableSPs(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Insert test data
	_, err = db.Exec(`
		INSERT INTO sp_pool (provider_id, status, added_at, last_crawl_price)
		VALUES
			('f01111', 'candidate', CURRENT_TIMESTAMP, 0.00000005),
			('f02222', 'active', CURRENT_TIMESTAMP, 0.00000003),
			('f03333', 'deal_failed', CURRENT_TIMESTAMP, 0.00000001),
			('f04444', 'candidate', CURRENT_TIMESTAMP, 0.001)
	`)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	// Count without price filter
	count, err := CountAvailableSPs(db, 1.0)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if count != 3 {
		t.Errorf("expected 3 available SPs (candidate + active, excludes deal_failed), got %d", count)
	}

	// Count with price filter
	count, err = CountAvailableSPs(db, 0.0000001)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if count != 2 {
		t.Errorf("expected 2 SPs under price (f01111 and f02222), got %d", count)
	}
}

func TestAddCandidateSP(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	err = AddCandidateSP(db, "f01234", 0.00000005, `["http","graphsync"]`)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify inserted
	var status string
	var price float64
	err = db.QueryRow(`
		SELECT status, last_crawl_price FROM sp_pool
		WHERE provider_id = 'f01234'
	`).Scan(&status, &price)
	if err != nil {
		t.Fatalf("failed to query inserted SP: %v", err)
	}

	if status != "candidate" {
		t.Errorf("expected status='candidate', got %s", status)
	}

	if price != 0.00000005 {
		t.Errorf("expected price=0.00000005, got %f", price)
	}
}

func TestAddCandidateSP_SkipsDuplicates(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Add first time
	err = AddCandidateSP(db, "f01234", 0.00000005, `["http"]`)
	if err != nil {
		t.Fatalf("expected no error on first add, got %v", err)
	}

	// Add again - should skip
	err = AddCandidateSP(db, "f01234", 0.00000003, `["http"]`)
	if err != nil {
		t.Fatalf("expected no error on duplicate add, got %v", err)
	}

	// Should keep original price (not update)
	var price float64
	err = db.QueryRow(`
		SELECT last_crawl_price FROM sp_pool WHERE provider_id = 'f01234'
	`).Scan(&price)
	if err != nil {
		t.Fatalf("failed to query SP: %v", err)
	}

	if price != 0.00000005 {
		t.Errorf("expected original price=0.00000005, got %f", price)
	}
}

func TestGetAvailableSPs(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Insert test data
	_, err = db.Exec(`
		INSERT INTO sp_pool (provider_id, status, added_at, last_crawl_price)
		VALUES
			('f01111', 'active', CURRENT_TIMESTAMP, 0.00000003),
			('f02222', 'candidate', CURRENT_TIMESTAMP, 0.00000005),
			('f03333', 'candidate', CURRENT_TIMESTAMP, 0.00000004),
			('f04444', 'deal_failed', CURRENT_TIMESTAMP, 0.00000001)
	`)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	// Get 2 SPs
	sps, err := GetAvailableSPs(db, 2, 0.0000001)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(sps) != 2 {
		t.Errorf("expected 2 SPs, got %d", len(sps))
	}

	// Should prefer active over candidate
	if len(sps) > 0 && sps[0] != "f01111" {
		t.Errorf("expected first SP to be f01111 (active), got %s", sps[0])
	}

	// Should exclude deal_failed
	for _, sp := range sps {
		if sp == "f04444" {
			t.Error("should not include deal_failed SP f04444")
		}
	}
}

func TestQuerySPsByStatus(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Insert test data
	_, err = db.Exec(`
		INSERT INTO sp_pool (provider_id, status, added_at, last_crawl_price)
		VALUES
			('f01111', 'active', CURRENT_TIMESTAMP, 0.00000003),
			('f02222', 'active', CURRENT_TIMESTAMP, 0.00000005),
			('f03333', 'candidate', CURRENT_TIMESTAMP, 0.00000004),
			('f04444', 'deal_failed', CURRENT_TIMESTAMP, 0.00000001)
	`)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	// Query active only
	active, err := QuerySPsByStatus(db, []string{"active"}, 10)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(active) != 2 {
		t.Errorf("expected 2 active SPs, got %d", len(active))
	}

	// Query active + candidate
	available, err := QuerySPsByStatus(db, []string{"active", "candidate"}, 10)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(available) != 3 {
		t.Errorf("expected 3 available SPs, got %d", len(available))
	}

	// Should not include deal_failed
	for _, sp := range available {
		if sp == "f04444" {
			t.Error("should not include deal_failed SP")
		}
	}
}

func TestQuerySPsByStatus_PriorityOrder(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Insert in random order
	_, err = db.Exec(`
		INSERT INTO sp_pool (provider_id, status, added_at, last_crawl_price)
		VALUES
			('f01111', 'candidate', CURRENT_TIMESTAMP, 0.00000005),
			('f02222', 'active', CURRENT_TIMESTAMP, 0.00000003),
			('f03333', 'candidate', CURRENT_TIMESTAMP, 0.00000004)
	`)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	// Query with priority: active first
	sps, err := QuerySPsByStatus(db, []string{"active", "candidate"}, 10)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// First result should be active
	if len(sps) < 1 || sps[0] != "f02222" {
		t.Errorf("expected first SP to be f02222 (active), got %v", sps)
	}
}
