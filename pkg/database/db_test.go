package database

import (
	"path/filepath"
	"testing"
)

func TestOpenDatabase_Success(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Verify WAL mode
	var journalMode string
	err = db.QueryRow("PRAGMA journal_mode").Scan(&journalMode)
	if err != nil {
		t.Fatalf("failed to query journal_mode: %v", err)
	}

	if journalMode != "wal" {
		t.Errorf("expected journal_mode=wal, got %s", journalMode)
	}
}

func TestOpenDatabase_CreatesTablesIfNotExist(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Verify crawl_results table exists
	var count int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type='table' AND name='crawl_results'
	`).Scan(&count)
	if err != nil {
		t.Fatalf("failed to query tables: %v", err)
	}

	if count != 1 {
		t.Errorf("expected crawl_results table to exist")
	}
}

func TestOpenDatabase_CreatesAllTables(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Verify all 3 tables exist
	tables := []string{"crawl_results", "sp_pool", "system_cache"}
	for _, tableName := range tables {
		var count int
		err = db.QueryRow(`
			SELECT COUNT(*) FROM sqlite_master
			WHERE type='table' AND name=?
		`, tableName).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query table %s: %v", tableName, err)
		}

		if count != 1 {
			t.Errorf("expected table %s to exist", tableName)
		}
	}
}

func TestOpenDatabase_CreatesIndexes(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Verify all 3 indexes exist
	expectedIndexes := []string{
		"idx_crawl_recent",
		"idx_sp_pool_status",
		"idx_sp_pool_price",
	}

	for _, indexName := range expectedIndexes {
		var count int
		err = db.QueryRow(`
			SELECT COUNT(*) FROM sqlite_master
			WHERE type='index' AND name=?
		`, indexName).Scan(&count)
		if err != nil {
			t.Fatalf("failed to query index %s: %v", indexName, err)
		}

		if count != 1 {
			t.Errorf("expected index %s to exist", indexName)
		}
	}
}

func TestOpenDatabase_Idempotent(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	// Open database first time
	db1, err := OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("first OpenDatabase call failed: %v", err)
	}
	defer db1.Close()

	// Insert test data
	_, err = db1.Exec(`
		INSERT INTO sp_pool (provider_id, status, added_at, last_crawl_price)
		VALUES ('f01234', 'candidate', CURRENT_TIMESTAMP, 0.00000005)
	`)
	if err != nil {
		t.Fatalf("failed to insert test data: %v", err)
	}

	// Close first connection
	db1.Close()

	// Open database second time
	db2, err := OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("second OpenDatabase call failed: %v", err)
	}
	defer db2.Close()

	// Verify data persists and schema is unchanged
	var price float64
	err = db2.QueryRow(`
		SELECT last_crawl_price FROM sp_pool WHERE provider_id = 'f01234'
	`).Scan(&price)
	if err != nil {
		t.Fatalf("failed to query test data: %v", err)
	}

	if price != 0.00000005 {
		t.Errorf("expected last_crawl_price=0.00000005, got %f", price)
	}

	// Verify all tables still exist
	var tableCount int
	err = db2.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type='table' AND name IN ('crawl_results', 'sp_pool', 'system_cache')
	`).Scan(&tableCount)
	if err != nil {
		t.Fatalf("failed to count tables: %v", err)
	}

	if tableCount != 3 {
		t.Errorf("expected 3 tables after second open, got %d", tableCount)
	}
}

func TestOpenDatabase_CreatesCrawlResultsTable(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Check table exists
	var count int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type='table' AND name='crawl_results'
	`).Scan(&count)
	if err != nil {
		t.Fatalf("failed to query tables: %v", err)
	}

	if count != 1 {
		t.Errorf("expected crawl_results table to exist")
	}

	// Check columns
	rows, err := db.Query("PRAGMA table_info(crawl_results)")
	if err != nil {
		t.Fatalf("failed to get table info: %v", err)
	}
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, type_ string
		var notnull, pk int
		var dflt_value interface{}
		err := rows.Scan(&cid, &name, &type_, &notnull, &dflt_value, &pk)
		if err != nil {
			t.Fatalf("failed to scan column info: %v", err)
		}
		columns[name] = true
	}

	requiredColumns := []string{"provider_id", "crawled_at", "reachable", "ping_ms", "protocols", "ask_price", "multiaddrs"}
	for _, col := range requiredColumns {
		if !columns[col] {
			t.Errorf("expected column %s to exist", col)
		}
	}
}

func TestOpenDatabase_CreatesSPPoolTable(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Check table exists
	var count int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type='table' AND name='sp_pool'
	`).Scan(&count)
	if err != nil {
		t.Fatalf("failed to query tables: %v", err)
	}

	if count != 1 {
		t.Errorf("expected sp_pool table to exist")
	}

	// Check columns
	rows, err := db.Query("PRAGMA table_info(sp_pool)")
	if err != nil {
		t.Fatalf("failed to get table info: %v", err)
	}
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, type_ string
		var notnull, pk int
		var dflt_value interface{}
		err := rows.Scan(&cid, &name, &type_, &notnull, &dflt_value, &pk)
		if err != nil {
			t.Fatalf("failed to scan column info: %v", err)
		}
		columns[name] = true
	}

	requiredColumns := []string{"provider_id", "status", "added_at", "deal_attempts", "last_crawl_price"}
	for _, col := range requiredColumns {
		if !columns[col] {
			t.Errorf("expected column %s to exist", col)
		}
	}
}

func TestSPPool_StatusConstraint(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Valid status should work
	_, err = db.Exec(`
		INSERT INTO sp_pool (provider_id, status, added_at)
		VALUES ('f01234', 'candidate', CURRENT_TIMESTAMP)
	`)
	if err != nil {
		t.Fatalf("expected valid status to work, got %v", err)
	}

	// Invalid status should fail
	_, err = db.Exec(`
		INSERT INTO sp_pool (provider_id, status, added_at)
		VALUES ('f05678', 'invalid_status', CURRENT_TIMESTAMP)
	`)
	if err == nil {
		t.Error("expected invalid status to fail")
	}
}

func TestOpenDatabase_CreatesDealsTable(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Check table exists
	var count int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type='table' AND name='deals'
	`).Scan(&count)
	if err != nil {
		t.Fatalf("failed to query tables: %v", err)
	}

	if count != 1 {
		t.Errorf("expected deals table to exist, got count=%d", count)
	}

	// Check columns
	rows, err := db.Query("PRAGMA table_info(deals)")
	if err != nil {
		t.Fatalf("failed to get table info: %v", err)
	}
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, type_ string
		var notnull, pk int
		var dflt_value interface{}
		err := rows.Scan(&cid, &name, &type_, &notnull, &dflt_value, &pk)
		if err != nil {
			t.Fatalf("failed to scan column info: %v", err)
		}
		columns[name] = true
	}

	requiredColumns := []string{"id", "provider_id", "car_file", "piece_cid", "attempted_at", "success", "error_message"}
	for _, col := range requiredColumns {
		if !columns[col] {
			t.Errorf("expected column %s to exist", col)
		}
	}
}

func TestSPPool_HasDealTrackingColumns(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	defer db.Close()

	// Insert test row
	_, err = db.Exec(`
		INSERT INTO sp_pool (
			provider_id, status, added_at,
			last_deal_timestamp, last_deal_error
		) VALUES (?, 'candidate', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 'test error')
	`, "f01234")
	if err != nil {
		t.Fatalf("failed to insert test row: %v", err)
	}

	// Query back
	var lastDeal, lastError string
	err = db.QueryRow(`
		SELECT last_deal_timestamp, last_deal_error
		FROM sp_pool WHERE provider_id = 'f01234'
	`).Scan(&lastDeal, &lastError)
	if err != nil {
		t.Fatalf("failed to query: %v", err)
	}

	if lastDeal == "" {
		t.Error("expected last_deal_timestamp to not be empty")
	}
	if lastError != "test error" {
		t.Errorf("expected last_deal_error='test error', got %s", lastError)
	}
}
