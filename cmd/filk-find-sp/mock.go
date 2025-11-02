package main

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/dannyob/filk/pkg/database"
)

// NewMockLotusClient creates a new mock Lotus client for testing
func NewMockLotusClient() *MockLotusClient {
	return &MockLotusClient{
		miners: []string{"f01000", "f02000", "f03000"},
		asks: map[string]*StorageAsk{
			"f01000": {
				Price:         "90", // ~0.00000009 FIL per GiB per epoch
				VerifiedPrice: "45",
				MinPieceSize:  34359738368, // 32 GiB
				MaxPieceSize:  34359738368,
			},
			"f02000": {
				Price:         "180", // ~0.00000018 FIL per GiB per epoch (will be filtered)
				VerifiedPrice: "90",
				MinPieceSize:  34359738368,
				MaxPieceSize:  34359738368,
			},
			"f03000": {
				Price:         "50", // ~0.00000005 FIL per GiB per epoch
				VerifiedPrice: "25",
				MinPieceSize:  34359738368,
				MaxPieceSize:  34359738368,
			},
		},
	}
}

// MockLotusClient is a mock implementation for testing
type MockLotusClient struct {
	miners []string
	asks   map[string]*StorageAsk
}

func (m *MockLotusClient) GetActiveMiners(ctx context.Context) ([]string, error) {
	return m.miners, nil
}

func (m *MockLotusClient) GetMinerAsk(ctx context.Context, miner string) (*StorageAsk, error) {
	ask, ok := m.asks[miner]
	if !ok {
		return nil, nil
	}
	return ask, nil
}

// seedMockPool adds mock SPs to pool for testing
func seedMockPool(db *sql.DB) error {
	mockSPs := []struct {
		id    string
		price float64
	}{
		{"f01111", 0.00000003},
		{"f02222", 0.00000005},
		{"f03333", 0.00000004},
		{"f04444", 0.00000006},
		{"f05555", 0.00000002},
	}

	for _, sp := range mockSPs {
		err := database.AddCandidateSP(db, sp.id, sp.price, `["http","graphsync"]`)
		if err != nil {
			return fmt.Errorf("failed to seed mock SP %s: %w", sp.id, err)
		}
	}

	return nil
}
