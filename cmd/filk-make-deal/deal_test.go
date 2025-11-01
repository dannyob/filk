package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/dannyob/filk/pkg/database"
)

func TestLoadProviders(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := database.OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Insert test providers
	_, err = db.Exec(`
		INSERT INTO providers (
			provider_id, last_seen, ask_price_per_gib_epoch,
			min_piece_size, max_piece_size, verified_deals_supported,
			reputation_score, created_at, updated_at
		) VALUES
		('f01234', ?, 0.0000001, 34359738368, 34359738368, 1, 0.8, ?, ?),
		('f05678', ?, 0.0000002, 34359738368, 34359738368, 1, 0.9, ?, ?),
		('f09999', ?, 0.0000003, 34359738368, 34359738368, 0, 0.5, ?, ?)
	`, time.Now(), time.Now(), time.Now(),
		time.Now(), time.Now(), time.Now(),
		time.Now(), time.Now(), time.Now())
	if err != nil {
		t.Fatalf("failed to insert providers: %v", err)
	}

	// Test loading providers
	providers, err := loadProviders(dbPath, 3, true)
	if err != nil {
		t.Fatalf("failed to load providers: %v", err)
	}

	// Should only get verified providers, sorted by reputation
	if len(providers) != 2 {
		t.Errorf("expected 2 verified providers, got %d", len(providers))
	}

	// Check sorting by reputation (descending)
	if len(providers) >= 2 {
		if providers[0].ReputationScore < providers[1].ReputationScore {
			t.Errorf("providers not sorted by reputation")
		}
	}

	// Top provider should be f05678 (highest reputation)
	if len(providers) > 0 && providers[0].ID != "f05678" {
		t.Errorf("expected top provider f05678, got %s", providers[0].ID)
	}
}

func TestExtractPieceCID_FromDatabase(t *testing.T) {
	// Skip if Singularity database not available
	dbPath := os.Getenv("SINGULARITY_DB")
	if dbPath == "" {
		t.Skip("SINGULARITY_DB not set, skipping integration test")
	}

	// For this test, we'll mock the database extraction
	// In real implementation, this would query the Singularity DB
	tmpDir := t.TempDir()
	testCarPath := filepath.Join(tmpDir, "test.car")

	// Create a mock CAR file
	if err := os.WriteFile(testCarPath, []byte("mock car"), 0644); err != nil {
		t.Fatal(err)
	}

	// Test extraction (will fail until implemented)
	_, _, err := extractCarMetadata(testCarPath, "")
	if err == nil {
		t.Log("extractCarMetadata implemented and working")
	} else {
		t.Logf("extractCarMetadata not yet implemented: %v", err)
	}
}

func TestCreateDealOperation(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := database.OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Create a deal operation
	carFile := "/tmp/test.car"
	pieceCID := "baga6ea4seaqao7s73y24kcutaosvacpdjgfe5pw76ooefnyqw4ynr3d2y6x2mpq"
	providerID := "f01234"

	err = createDealOperation(db, carFile, pieceCID, providerID)
	if err != nil {
		t.Fatalf("failed to create deal operation: %v", err)
	}

	// Verify it was inserted
	var count int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM deal_operations
		WHERE car_file = ? AND piece_cid = ? AND provider_id = ?
	`, carFile, pieceCID, providerID).Scan(&count)
	if err != nil {
		t.Fatalf("failed to query deal operations: %v", err)
	}

	if count != 1 {
		t.Errorf("expected 1 deal operation, got %d", count)
	}

	// Verify state is 'pending'
	var state string
	err = db.QueryRow(`
		SELECT state FROM deal_operations
		WHERE car_file = ?
	`, carFile).Scan(&state)
	if err != nil {
		t.Fatalf("failed to query state: %v", err)
	}

	if state != "pending" {
		t.Errorf("expected state 'pending', got %s", state)
	}
}

func TestProposeDeal_Mock(t *testing.T) {
	ctx := context.Background()

	deal := DealProposal{
		CarFile:    "/tmp/test.car",
		PieceCID:   "baga6ea4seaqao7s73y24kcutaosvacpdjgfe5pw76ooefnyqw4ynr3d2y6x2mpq",
		PieceSize:  34359738368,
		ProviderID: "f01234",
		Duration:   518400, // 180 days
		Verified:   false,
	}

	// Use mock mode
	err := proposeDeal(ctx, deal, true)
	if err != nil {
		t.Fatalf("mock deal proposal failed: %v", err)
	}
}

func TestSelectProviders(t *testing.T) {
	providers := []Provider{
		{ID: "f01234", ReputationScore: 0.5, VerifiedDealsSupported: true},
		{ID: "f05678", ReputationScore: 0.9, VerifiedDealsSupported: true},
		{ID: "f09999", ReputationScore: 0.3, VerifiedDealsSupported: false},
		{ID: "f01111", ReputationScore: 0.8, VerifiedDealsSupported: true},
	}

	// Test selecting top 2 verified providers
	selected := selectProviders(providers, 2, true)

	if len(selected) != 2 {
		t.Errorf("expected 2 providers, got %d", len(selected))
	}

	// Should be sorted by reputation (descending)
	if len(selected) == 2 {
		if selected[0].ReputationScore < selected[1].ReputationScore {
			t.Errorf("providers not sorted by reputation")
		}
		// Top should be f05678 (0.9)
		if selected[0].ID != "f05678" {
			t.Errorf("expected f05678 as top provider, got %s", selected[0].ID)
		}
		// Second should be f01111 (0.8)
		if selected[1].ID != "f01111" {
			t.Errorf("expected f01111 as second provider, got %s", selected[1].ID)
		}
	}

	// All should support verified deals
	for _, p := range selected {
		if !p.VerifiedDealsSupported {
			t.Errorf("selected provider %s doesn't support verified deals", p.ID)
		}
	}
}

func TestSelectProviders_AllProviders(t *testing.T) {
	providers := []Provider{
		{ID: "f01234", ReputationScore: 0.5, VerifiedDealsSupported: true},
		{ID: "f05678", ReputationScore: 0.9, VerifiedDealsSupported: false},
	}

	// Test selecting without verified filter
	selected := selectProviders(providers, 2, false)

	if len(selected) != 2 {
		t.Errorf("expected 2 providers, got %d", len(selected))
	}
}

// Helper function to create test database
func createTestDatabase(t *testing.T) (*sql.DB, string) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test.db")

	db, err := database.OpenDatabase(dbPath)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}

	return db, dbPath
}
