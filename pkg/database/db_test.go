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

	// Verify providers table exists
	var count int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type='table' AND name='providers'
	`).Scan(&count)
	if err != nil {
		t.Fatalf("failed to query tables: %v", err)
	}

	if count != 1 {
		t.Errorf("expected providers table to exist")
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
	tables := []string{"providers", "retrieval_checks", "deal_operations"}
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

	// Verify all 6 indexes exist
	expectedIndexes := []string{
		"idx_providers_reputation",
		"idx_providers_last_seen",
		"idx_retrieval_checks_deal",
		"idx_retrieval_checks_provider",
		"idx_deal_ops_car",
		"idx_deal_ops_state",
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
		INSERT INTO providers (provider_id, reputation_score)
		VALUES ('f01234', 95.5)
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
	var reputationScore float64
	err = db2.QueryRow(`
		SELECT reputation_score FROM providers WHERE provider_id = 'f01234'
	`).Scan(&reputationScore)
	if err != nil {
		t.Fatalf("failed to query test data: %v", err)
	}

	if reputationScore != 95.5 {
		t.Errorf("expected reputation_score=95.5, got %f", reputationScore)
	}

	// Verify all tables still exist
	var tableCount int
	err = db2.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type='table' AND name IN ('providers', 'retrieval_checks', 'deal_operations')
	`).Scan(&tableCount)
	if err != nil {
		t.Fatalf("failed to count tables: %v", err)
	}

	if tableCount != 3 {
		t.Errorf("expected 3 tables after second open, got %d", tableCount)
	}
}
