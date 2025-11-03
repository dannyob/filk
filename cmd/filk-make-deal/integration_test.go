package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dannyob/filk/pkg/database"
)

// TestIntegration_QuerySPPool tests the full workflow of querying sp_pool
func TestIntegration_QuerySPPool(t *testing.T) {
	tmpDir := t.TempDir()
	singularityDB := filepath.Join(tmpDir, "singularity.db")
	filToolsDB := singularityDB + ".filtools"

	// Setup database with SPs
	db, err := database.OpenDatabase(filToolsDB)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Add test SPs
	err = database.AddCandidateSP(db, "f01111", 0.00000003, `["http"]`)
	if err != nil {
		t.Fatalf("failed to add candidate: %v", err)
	}
	err = database.AddCandidateSP(db, "f02222", 0.00000005, `["http"]`)
	if err != nil {
		t.Fatalf("failed to add candidate: %v", err)
	}

	// Mark one as active
	err = database.MarkSPInUse(db, "f01111")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}
	err = database.MarkSPDealSuccess(db, "f01111")
	if err != nil {
		t.Fatalf("failed to mark success: %v", err)
	}

	// Load providers from pool
	providers, err := loadProvidersFromPool(db, 2)
	if err != nil {
		t.Fatalf("failed to load providers: %v", err)
	}

	// Should get both, with active first
	if len(providers) != 2 {
		t.Errorf("expected 2 providers, got %d", len(providers))
	}
	if len(providers) > 0 && providers[0] != "f01111" {
		t.Errorf("expected active SP f01111 first, got %s", providers[0])
	}
}

// TestIntegration_ThresholdFailure tests the 3-strike failure logic
func TestIntegration_ThresholdFailure(t *testing.T) {
	tmpDir := t.TempDir()
	filToolsDB := filepath.Join(tmpDir, "test.db")

	db, err := database.OpenDatabase(filToolsDB)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Add candidate
	err = database.AddCandidateSP(db, "f01111", 0.00000003, `["http"]`)
	if err != nil {
		t.Fatalf("failed to add candidate: %v", err)
	}

	// Verify initial status
	var status string
	err = db.QueryRow(`SELECT status FROM sp_pool WHERE provider_id = ?`, "f01111").Scan(&status)
	if err != nil {
		t.Fatalf("failed to query status: %v", err)
	}
	if status != "candidate" {
		t.Errorf("expected initial status 'candidate', got %s", status)
	}

	// First failure
	err = database.MarkSPInUse(db, "f01111")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}
	err = database.MarkSPDealFailure(db, "f01111", "error 1")
	if err != nil {
		t.Fatalf("failed to mark failure 1: %v", err)
	}

	// Should still be candidate
	err = db.QueryRow(`SELECT status FROM sp_pool WHERE provider_id = ?`, "f01111").Scan(&status)
	if err != nil {
		t.Fatalf("failed to query status: %v", err)
	}
	if status != "candidate" {
		t.Errorf("after 1 failure: expected 'candidate', got %s", status)
	}

	// Second failure
	err = database.MarkSPInUse(db, "f01111")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}
	err = database.MarkSPDealFailure(db, "f01111", "error 2")
	if err != nil {
		t.Fatalf("failed to mark failure 2: %v", err)
	}

	// Still candidate
	err = db.QueryRow(`SELECT status FROM sp_pool WHERE provider_id = ?`, "f01111").Scan(&status)
	if err != nil {
		t.Fatalf("failed to query status: %v", err)
	}
	if status != "candidate" {
		t.Errorf("after 2 failures: expected 'candidate', got %s", status)
	}

	// Third failure - should trigger deal_failed
	err = database.MarkSPInUse(db, "f01111")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}
	err = database.MarkSPDealFailure(db, "f01111", "error 3")
	if err != nil {
		t.Fatalf("failed to mark failure 3: %v", err)
	}

	// Now should be deal_failed
	err = db.QueryRow(`SELECT status FROM sp_pool WHERE provider_id = ?`, "f01111").Scan(&status)
	if err != nil {
		t.Fatalf("failed to query status: %v", err)
	}
	if status != "deal_failed" {
		t.Errorf("after 3 failures: expected 'deal_failed', got %s", status)
	}

	// Verify deal_failed SP excluded from queries
	providers, err := loadProvidersFromPool(db, 5)
	if err != nil {
		t.Fatalf("failed to load providers: %v", err)
	}
	if len(providers) != 0 {
		t.Errorf("expected 0 providers (deal_failed excluded), got %d", len(providers))
	}
}

// TestIntegration_DealsLogging tests that deals are logged correctly
func TestIntegration_DealsLogging(t *testing.T) {
	tmpDir := t.TempDir()
	filToolsDB := filepath.Join(tmpDir, "test.db")

	db, err := database.OpenDatabase(filToolsDB)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Add SP
	err = database.AddCandidateSP(db, "f01111", 0.00000003, `["http"]`)
	if err != nil {
		t.Fatalf("failed to add candidate: %v", err)
	}

	// Simulate successful deal
	carFile := "/tmp/test.car"
	pieceCID := "baga6ea4seaqao7s73y24kcutaosvacpdjgfe5pw76ooefnyqw4ynr3d2y6x2mpq"

	err = database.MarkSPInUse(db, "f01111")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}
	err = database.MarkSPDealSuccess(db, "f01111")
	if err != nil {
		t.Fatalf("failed to mark success: %v", err)
	}
	err = database.LogDeal(db, "f01111", carFile, pieceCID, true, "")
	if err != nil {
		t.Fatalf("failed to log deal: %v", err)
	}

	// Verify logged
	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM deals WHERE provider_id = ? AND success = 1`, "f01111").Scan(&count)
	if err != nil {
		t.Fatalf("failed to query deals: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 successful deal logged, got %d", count)
	}

	// Simulate failed deal
	err = database.MarkSPInUse(db, "f01111")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}
	err = database.MarkSPDealFailure(db, "f01111", "test error")
	if err != nil {
		t.Fatalf("failed to mark failure: %v", err)
	}
	err = database.LogDeal(db, "f01111", carFile, pieceCID, false, "test error")
	if err != nil {
		t.Fatalf("failed to log deal: %v", err)
	}

	// Verify both logged
	err = db.QueryRow(`SELECT COUNT(*) FROM deals WHERE provider_id = ?`, "f01111").Scan(&count)
	if err != nil {
		t.Fatalf("failed to query deals: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2 deals logged, got %d", count)
	}

	// Verify error message stored
	var errorMsg string
	err = db.QueryRow(`SELECT error_message FROM deals WHERE success = 0 AND provider_id = ?`, "f01111").Scan(&errorMsg)
	if err != nil {
		t.Fatalf("failed to query error message: %v", err)
	}
	if errorMsg != "test error" {
		t.Errorf("expected error message 'test error', got %s", errorMsg)
	}
}

// TestIntegration_StdinInput tests reading providers from stdin
func TestIntegration_StdinInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "comma-separated",
			input: "f01234,f05678,f09012",
			want:  []string{"f01234", "f05678", "f09012"},
		},
		{
			name:  "with whitespace",
			input: "f01234, f05678 , f09012",
			want:  []string{"f01234", "f05678", "f09012"},
		},
		{
			name:  "single provider",
			input: "f01234",
			want:  []string{"f01234"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.input)
			got, err := readProvidersFromReader(reader)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("expected %d providers, got %d", len(tt.want), len(got))
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("provider[%d]: expected %s, got %s", i, tt.want[i], got[i])
				}
			}
		})
	}
}

// TestIntegration_MockDealProposal tests the full deal proposal flow in mock mode
func TestIntegration_MockDealProposal(t *testing.T) {
	tmpDir := t.TempDir()
	filToolsDB := filepath.Join(tmpDir, "test.db")
	carFile := filepath.Join(tmpDir, "test.car")

	// Create mock CAR file
	if err := os.WriteFile(carFile, []byte("mock car data"), 0644); err != nil {
		t.Fatalf("failed to create mock CAR: %v", err)
	}

	// Setup database
	db, err := database.OpenDatabase(filToolsDB)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Add test SPs
	err = database.AddCandidateSP(db, "f01111", 0.00000003, `["http"]`)
	if err != nil {
		t.Fatalf("failed to add candidate: %v", err)
	}

	// Simulate deal proposal
	ctx := context.Background()
	deal := DealProposal{
		CarFile:    carFile,
		PieceCID:   "baga6ea4seaqao7s73y24kcutaosvacpdjgfe5pw76ooefnyqw4ynr3d2y6x2mpq",
		PieceSize:  34359738368,
		ProviderID: "f01111",
		Duration:   518400,
		Verified:   false,
	}

	// Mark in use
	err = database.MarkSPInUse(db, "f01111")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}

	// Propose deal in mock mode
	err = proposeDeal(ctx, deal, true)
	if err != nil {
		t.Fatalf("mock deal proposal failed: %v", err)
	}

	// Mark success
	err = database.MarkSPDealSuccess(db, "f01111")
	if err != nil {
		t.Fatalf("failed to mark success: %v", err)
	}

	// Log deal
	err = database.LogDeal(db, "f01111", carFile, deal.PieceCID, true, "")
	if err != nil {
		t.Fatalf("failed to log deal: %v", err)
	}

	// Verify status is now active
	var status string
	err = db.QueryRow(`SELECT status FROM sp_pool WHERE provider_id = ?`, "f01111").Scan(&status)
	if err != nil {
		t.Fatalf("failed to query status: %v", err)
	}
	if status != "active" {
		t.Errorf("expected status 'active' after success, got %s", status)
	}

	// Verify deal logged
	var count int
	err = db.QueryRow(`SELECT COUNT(*) FROM deals WHERE provider_id = ? AND success = 1`, "f01111").Scan(&count)
	if err != nil {
		t.Fatalf("failed to query deals: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 deal logged, got %d", count)
	}
}

// TestIntegration_ActiveSPPriority tests that active SPs are prioritized over candidates
func TestIntegration_ActiveSPPriority(t *testing.T) {
	tmpDir := t.TempDir()
	filToolsDB := filepath.Join(tmpDir, "test.db")

	db, err := database.OpenDatabase(filToolsDB)
	if err != nil {
		t.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	// Add candidates
	for _, id := range []string{"f01111", "f02222", "f03333"} {
		err = database.AddCandidateSP(db, id, 0.00000003, `["http"]`)
		if err != nil {
			t.Fatalf("failed to add candidate %s: %v", id, err)
		}
	}

	// Make f02222 active
	err = database.MarkSPInUse(db, "f02222")
	if err != nil {
		t.Fatalf("failed to mark in use: %v", err)
	}
	err = database.MarkSPDealSuccess(db, "f02222")
	if err != nil {
		t.Fatalf("failed to mark success: %v", err)
	}

	// Query all SPs
	providers, err := loadProvidersFromPool(db, 10)
	if err != nil {
		t.Fatalf("failed to load providers: %v", err)
	}

	// Should get all 3
	if len(providers) != 3 {
		t.Errorf("expected 3 providers, got %d", len(providers))
	}

	// Active SP (f02222) should be first
	if len(providers) > 0 && providers[0] != "f02222" {
		t.Errorf("expected active SP f02222 first, got %s", providers[0])
	}
}
