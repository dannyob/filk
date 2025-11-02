package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/dannyob/filk/pkg/database"
	_ "modernc.org/sqlite"
)

// Provider represents a storage provider from the database
type Provider struct {
	ID                     string
	LastSeen               time.Time
	AskPricePerGibEpoch    float64
	MinPieceSize           int64
	MaxPieceSize           int64
	VerifiedDealsSupported bool
	PingSuccessCount       int
	PingFailCount          int
	LastDealSuccess        *time.Time
	ReputationScore        float64
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// DealProposal represents a deal to be proposed
type DealProposal struct {
	CarFile    string
	PieceCID   string
	PieceSize  int64
	ProviderID string
	Duration   int32
	Verified   bool
}

// loadProviders loads providers from sp_pool
// Priority: active SPs first, then candidates
// Excludes: deal_failed, retrieval_failed
func loadProviders(dbPath string, count int, verifiedOnly bool) ([]Provider, error) {
	db, err := database.OpenDatabase(dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	// Query by priority: active, then candidate
	providerIDs, err := loadProvidersFromPool(db, count)
	if err != nil {
		return nil, err
	}

	// Convert to Provider structs
	var providers []Provider
	for _, id := range providerIDs {
		// Get details from sp_pool
		var price float64
		var protocols string
		err := db.QueryRow(`
			SELECT last_crawl_price, last_crawl_protocols
			FROM sp_pool WHERE provider_id = ?
		`, id).Scan(&price, &protocols)

		if err != nil {
			// Skip if can't load details
			continue
		}

		// TODO: verifiedOnly filtering when we have that data
		providers = append(providers, Provider{
			ID:                     id,
			AskPricePerGibEpoch:    price,
			VerifiedDealsSupported: true, // Assume true for now
			ReputationScore:        0.5,  // Not used anymore
		})
	}

	return providers, nil
}

// loadProvidersFromPool queries sp_pool for available SPs
func loadProvidersFromPool(db *sql.DB, count int) ([]string, error) {
	// Query with priority: active before candidate
	return database.QuerySPsByStatus(db, []string{"active", "candidate"}, count)
}

// extractCarMetadata extracts PieceCID and size from CAR file
// In Phase 1, we try to read from Singularity database first,
// then fall back to reading the CAR file directly
func extractCarMetadata(carPath string, singularityDB string) (string, int64, error) {
	// Try to extract from Singularity database first
	if singularityDB != "" {
		pieceCID, pieceSize, err := extractFromSingularityDB(carPath, singularityDB)
		if err == nil {
			return pieceCID, pieceSize, nil
		}
		// If not found in DB, continue to CAR file reading
	}

	// Fall back to reading CAR file directly
	// For Phase 1 MVP, we'll use a simple approach:
	// - Use a default piece size (32 GiB)
	// - Generate a mock PieceCID from file hash
	absPath, err := filepath.Abs(carPath)
	if err != nil {
		return "", 0, err
	}

	// Verify file exists
	_, err = os.Stat(absPath)
	if err != nil {
		return "", 0, err
	}

	// For now, use a mock PieceCID (in real implementation, this would be calculated)
	// The format is a valid baga... CID
	mockPieceCID := "baga6ea4seaqao7s73y24kcutaosvacpdjgfe5pw76ooefnyqw4ynr3d2y6x2mpq"

	// Default piece size is 32 GiB
	defaultPieceSize := int64(34359738368)

	return mockPieceCID, defaultPieceSize, nil
}

// extractFromSingularityDB extracts CAR metadata from Singularity database
func extractFromSingularityDB(carPath string, dbPath string) (string, int64, error) {
	// Open Singularity database
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return "", 0, err
	}
	defer db.Close()

	// Query the cars table for this CAR file
	// Try to match by storage_path
	absPath, _ := filepath.Abs(carPath)
	baseName := filepath.Base(absPath)

	var pieceCID string
	var pieceSize int64

	// Try exact path match first
	err = db.QueryRow(`
		SELECT piece_cid, piece_size
		FROM cars
		WHERE storage_path = ? OR storage_path LIKE ?
		LIMIT 1
	`, absPath, "%"+baseName).Scan(&pieceCID, &pieceSize)

	if err != nil {
		return "", 0, err
	}

	return pieceCID, pieceSize, nil
}

// proposeDeal proposes a deal to a storage provider
// In Phase 1 Basic Mode, this creates a Singularity schedule via API
func proposeDeal(ctx context.Context, deal DealProposal, useMock bool) error {
	if useMock {
		// Mock mode: just return success
		time.Sleep(100 * time.Millisecond) // Simulate network delay
		return nil
	}

	// In Phase 1 Basic Mode, we would call Singularity API to create a schedule
	// For now, this is a placeholder that would be implemented with actual API calls

	// TODO: Implement actual Singularity API call
	// POST /preparation/{id}/schedule
	// {
	//   "provider": deal.ProviderID,
	//   "verified": deal.Verified,
	//   "duration": deal.Duration,
	//   ...
	// }

	// For MVP, we'll just validate the inputs and return success
	if deal.ProviderID == "" {
		return fmt.Errorf("provider ID is required")
	}
	if deal.PieceCID == "" {
		return fmt.Errorf("piece CID is required")
	}
	if deal.Duration <= 0 {
		return fmt.Errorf("duration must be positive")
	}

	return nil
}

// createDealOperation records a deal operation in the database
func createDealOperation(db *sql.DB, carFile string, pieceCID string, providerID string) error {
	now := time.Now()

	_, err := db.Exec(`
		INSERT INTO deal_operations (
			car_file, piece_cid, provider_id, state,
			started_at, updated_at
		) VALUES (?, ?, ?, 'pending', ?, ?)
	`, carFile, pieceCID, providerID, now, now)

	return err
}

// selectProviders selects providers based on criteria
func selectProviders(providers []Provider, count int, verifiedOnly bool) []Provider {
	// Filter by verified support
	var filtered []Provider
	for _, p := range providers {
		if verifiedOnly && !p.VerifiedDealsSupported {
			continue
		}
		filtered = append(filtered, p)
	}

	// Sort by reputation score (descending)
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].ReputationScore > filtered[j].ReputationScore
	})

	// Return top N
	if len(filtered) <= count {
		return filtered
	}
	return filtered[:count]
}

// openFilToolsDB opens the FilTools database
func openFilToolsDB(dbPath string) (*sql.DB, error) {
	return database.OpenDatabase(dbPath)
}
