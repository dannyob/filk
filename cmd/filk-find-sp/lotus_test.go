package main

import (
	"context"
	"testing"
)

func TestLotusClient_GetActiveMiners(t *testing.T) {
	client := NewMockLotusClient()
	ctx := context.Background()

	miners, err := client.GetActiveMiners(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(miners) != 3 {
		t.Errorf("expected 3 miners, got %d", len(miners))
	}

	expectedMiners := map[string]bool{
		"f01000": true,
		"f02000": true,
		"f03000": true,
	}

	for _, miner := range miners {
		if !expectedMiners[miner] {
			t.Errorf("unexpected miner: %s", miner)
		}
	}
}

func TestLotusClient_GetMinerAsk(t *testing.T) {
	client := NewMockLotusClient()
	ctx := context.Background()

	ask, err := client.GetMinerAsk(ctx, "f01000")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if ask == nil {
		t.Fatal("expected ask, got nil")
	}

	if ask.Price != "90" {
		t.Errorf("expected price 90, got %s", ask.Price)
	}

	if ask.MinPieceSize != 34359738368 {
		t.Errorf("expected min piece size 34359738368, got %d", ask.MinPieceSize)
	}
}

func TestFilterProviders_ByMaxPrice(t *testing.T) {
	providers := []Provider{
		{ID: "f01000", AskPricePerGibEpoch: 0.000001},
		{ID: "f02000", AskPricePerGibEpoch: 0.000002},
		{ID: "f03000", AskPricePerGibEpoch: 0.0000005},
	}

	maxPrice := 0.0000015
	filtered := filterByMaxPrice(providers, maxPrice)

	if len(filtered) != 2 {
		t.Errorf("expected 2 providers, got %d", len(filtered))
	}

	// Verify f01000 and f03000 are in filtered list
	found := make(map[string]bool)
	for _, p := range filtered {
		found[p.ID] = true
	}

	if !found["f01000"] {
		t.Error("expected f01000 in filtered list")
	}
	if !found["f03000"] {
		t.Error("expected f03000 in filtered list")
	}
	if found["f02000"] {
		t.Error("did not expect f02000 in filtered list")
	}
}

func TestFilterProviders_ByVerifiedOnly(t *testing.T) {
	providers := []Provider{
		{ID: "f01000", VerifiedDealsSupported: true},
		{ID: "f02000", VerifiedDealsSupported: false},
		{ID: "f03000", VerifiedDealsSupported: true},
	}

	filtered := filterByVerifiedOnly(providers, true)

	if len(filtered) != 2 {
		t.Errorf("expected 2 providers, got %d", len(filtered))
	}

	for _, p := range filtered {
		if !p.VerifiedDealsSupported {
			t.Errorf("provider %s should support verified deals", p.ID)
		}
	}
}

func TestFilterProviders_MinProviders(t *testing.T) {
	providers := []Provider{
		{ID: "f01000", AskPricePerGibEpoch: 0.000001, ReputationScore: 0.9},
		{ID: "f02000", AskPricePerGibEpoch: 0.000002, ReputationScore: 0.8},
		{ID: "f03000", AskPricePerGibEpoch: 0.0000005, ReputationScore: 0.95},
		{ID: "f04000", AskPricePerGibEpoch: 0.0000008, ReputationScore: 0.85},
		{ID: "f05000", AskPricePerGibEpoch: 0.0000012, ReputationScore: 0.7},
	}

	minProviders := 3
	selected := selectTopProviders(providers, minProviders)

	if len(selected) != 3 {
		t.Errorf("expected 3 providers, got %d", len(selected))
	}

	// Verify sorted by reputation score (descending)
	for i := 0; i < len(selected)-1; i++ {
		if selected[i].ReputationScore < selected[i+1].ReputationScore {
			t.Errorf("providers not sorted by reputation score")
		}
	}
}

// TestSaveProvidersToDatabase - Commented out - old schema test
// This test uses the old providers table which was replaced with sp_pool
// Will be reimplemented with new pool-based architecture in Task 6+
/*
func TestSaveProvidersToDatabase(t *testing.T) {
	// This test will verify database integration
	tmpDir := t.TempDir()
	dbPath := tmpDir + "/test.db"

	providers := []Provider{
		{
			ID:                     "f01000",
			LastSeen:               time.Now(),
			AskPricePerGibEpoch:    0.000001,
			MinPieceSize:           34359738368,
			MaxPieceSize:           34359738368,
			VerifiedDealsSupported: true,
			ReputationScore:        0.9,
		},
	}

	err := saveProviders(dbPath, providers)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify providers were saved
	loaded, err := loadProviders(dbPath)
	if err != nil {
		t.Fatalf("expected no error loading providers, got %v", err)
	}

	if len(loaded) != 1 {
		t.Errorf("expected 1 provider, got %d", len(loaded))
	}

	if loaded[0].ID != "f01000" {
		t.Errorf("expected provider f01000, got %s", loaded[0].ID)
	}
}
*/
