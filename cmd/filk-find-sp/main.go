package main

import (
	"context"
	"fmt"
	"os"
	"sort"
	"time"

	"github.com/dannyob/filk/pkg/config"
	"github.com/dannyob/filk/pkg/database"
	"github.com/urfave/cli/v2"
)

// Provider represents a storage provider with metadata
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

func main() {
	app := &cli.App{
		Name:  "filk-find-sp",
		Usage: "Discover and rank Filecoin storage providers",
		Description: `Queries the Filecoin network to discover active storage providers,
filters them by price and capabilities, and saves them to the database
for use by fil-make-deal.`,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to config file",
				Value:   func() string { path, _ := config.DefaultConfigPath(); return path }(),
			},
			&cli.IntFlag{
				Name:  "min-providers",
				Usage: "Minimum number of providers to discover",
				Value: 10,
			},
			&cli.Float64Flag{
				Name:  "max-price",
				Usage: "Maximum ask price per GiB per epoch (FIL)",
				Value: 0.0000001,
			},
			&cli.BoolFlag{
				Name:  "verified-only",
				Usage: "Only include providers that support verified deals",
				Value: false,
			},
			&cli.BoolFlag{
				Name:  "mock",
				Usage: "Use mock data instead of querying Lotus (for testing)",
				Value: false,
			},
		},
		Action: runFindSP,
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runFindSP(c *cli.Context) error {
	fmt.Printf("🔍 Discovering Filecoin storage providers...\n\n")

	// Load config
	cfg, err := config.LoadConfig(c.String("config"))
	if err != nil {
		// If config doesn't exist, use defaults
		cfg = &config.Config{}
		cfg.Singularity.Database = os.Getenv("SINGULARITY_DB")
		if cfg.Singularity.Database == "" {
			cfg.Singularity.Database = "singularity.db"
		}
		cfg.Lotus.API = "https://api.node.glif.io/rpc/v1"
		cfg.Lotus.Token = os.Getenv("LOTUS_TOKEN")
	}

	minProviders := c.Int("min-providers")
	maxPrice := c.Float64("max-price")
	verifiedOnly := c.Bool("verified-only")
	useMock := c.Bool("mock")

	fmt.Printf("Configuration:\n")
	fmt.Printf("  Min providers: %d\n", minProviders)
	fmt.Printf("  Max price: %.10f FIL/GiB/epoch\n", maxPrice)
	fmt.Printf("  Verified only: %v\n", verifiedOnly)
	fmt.Printf("  Lotus API: %s\n", cfg.Lotus.API)
	if useMock {
		fmt.Printf("  Mode: MOCK (using test data)\n")
	}
	fmt.Printf("\n")

	ctx := context.Background()

	// Create Lotus client
	var client LotusClientInterface
	if useMock {
		client = NewMockLotusClient()
		fmt.Printf("✓ Using mock Lotus client\n")
	} else {
		lotusClient, err := NewLotusClient(cfg.Lotus.API, cfg.Lotus.Token)
		if err != nil {
			return fmt.Errorf("failed to create Lotus client: %w", err)
		}
		client = lotusClient
		fmt.Printf("✓ Connected to Lotus API\n")
	}

	// Get active miners
	fmt.Printf("📡 Querying active miners...\n")
	miners, err := client.GetActiveMiners(ctx)
	if err != nil {
		return fmt.Errorf("failed to get active miners: %w", err)
	}
	fmt.Printf("✓ Found %d active miners\n\n", len(miners))

	// Query each miner's ask
	fmt.Printf("💰 Fetching storage asks...\n")
	var providers []Provider
	for i, miner := range miners {
		if i%10 == 0 && i > 0 {
			fmt.Printf("  Progress: %d/%d\n", i, len(miners))
		}

		ask, err := client.GetMinerAsk(ctx, miner)
		if err != nil {
			// Skip miners we can't query
			continue
		}
		if ask == nil {
			continue
		}

		// Convert ask price to FIL per GiB per epoch
		pricePerGibEpoch := calculatePricePerGibEpoch(ask.Price, ask.MinPieceSize)

		provider := Provider{
			ID:                     miner,
			LastSeen:               time.Now(),
			AskPricePerGibEpoch:    pricePerGibEpoch,
			MinPieceSize:           ask.MinPieceSize,
			MaxPieceSize:           ask.MaxPieceSize,
			VerifiedDealsSupported: len(ask.VerifiedPrice) > 0,
			ReputationScore:        0.5, // Default score
			CreatedAt:              time.Now(),
			UpdatedAt:              time.Now(),
		}

		providers = append(providers, provider)
	}
	fmt.Printf("✓ Retrieved %d provider asks\n\n", len(providers))

	// Filter by max price
	fmt.Printf("🔍 Filtering providers...\n")
	providers = filterByMaxPrice(providers, maxPrice)
	fmt.Printf("  After price filter: %d providers\n", len(providers))

	// Filter by verified deals support
	if verifiedOnly {
		providers = filterByVerifiedOnly(providers, true)
		fmt.Printf("  After verified filter: %d providers\n", len(providers))
	}

	// Select top providers by reputation
	providers = selectTopProviders(providers, minProviders)
	fmt.Printf("  Selected top %d providers\n\n", len(providers))

	if len(providers) == 0 {
		return fmt.Errorf("no providers found matching criteria")
	}

	// Open database
	dbPath := cfg.Singularity.Database
	// If it's a Singularity database path, we need to connect to it
	// But we'll use our own database for FilTools data
	filToolsDB := dbPath + ".filtools"

	fmt.Printf("💾 Saving to database: %s\n", filToolsDB)
	if err := saveProviders(filToolsDB, providers); err != nil {
		return fmt.Errorf("failed to save providers: %w", err)
	}

	fmt.Printf("\n✅ Successfully discovered %d storage providers\n", len(providers))
	fmt.Printf("\nTop 5 providers by reputation:\n")
	for i := 0; i < len(providers) && i < 5; i++ {
		p := providers[i]
		fmt.Printf("  %d. %s - Price: %.10f FIL/GiB/epoch, Verified: %v\n",
			i+1, p.ID, p.AskPricePerGibEpoch, p.VerifiedDealsSupported)
	}

	return nil
}

// filterByMaxPrice filters providers by maximum price
func filterByMaxPrice(providers []Provider, maxPrice float64) []Provider {
	var filtered []Provider
	for _, p := range providers {
		if p.AskPricePerGibEpoch <= maxPrice {
			filtered = append(filtered, p)
		}
	}
	return filtered
}

// filterByVerifiedOnly filters providers that support verified deals
func filterByVerifiedOnly(providers []Provider, verifiedOnly bool) []Provider {
	if !verifiedOnly {
		return providers
	}

	var filtered []Provider
	for _, p := range providers {
		if p.VerifiedDealsSupported {
			filtered = append(filtered, p)
		}
	}
	return filtered
}

// selectTopProviders selects the top N providers by reputation score
func selectTopProviders(providers []Provider, minCount int) []Provider {
	// Sort by reputation score (descending)
	sort.Slice(providers, func(i, j int) bool {
		return providers[i].ReputationScore > providers[j].ReputationScore
	})

	if len(providers) <= minCount {
		return providers
	}

	return providers[:minCount]
}

// calculatePricePerGibEpoch converts attoFIL per byte per epoch to FIL per GiB per epoch
func calculatePricePerGibEpoch(priceStr string, pieceSize int64) float64 {
	// Parse price as attoFIL (1e-18 FIL) or nanoFIL (1e-9 FIL)
	// The price string from Lotus is typically in attoFIL per byte per epoch

	// For mock data, the prices are in nanoFIL (e.g., "1000000000" = 1 nanoFIL)
	// Convert to FIL per GiB per epoch

	var price int64
	fmt.Sscanf(priceStr, "%d", &price)

	if price == 0 {
		return 0.0000001 // Default small value
	}

	// Calculate FIL per GiB per epoch
	// price is in attoFIL per byte per epoch
	// 1 GiB = 1024^3 bytes
	// 1 FIL = 10^18 attoFIL

	bytesPerGib := int64(1024 * 1024 * 1024)
	attoFILPerFIL := 1e18

	pricePerGibEpoch := float64(price) * float64(bytesPerGib) / attoFILPerFIL

	return pricePerGibEpoch
}

// saveProviders saves providers to the database
func saveProviders(dbPath string, providers []Provider) error {
	db, err := database.OpenDatabase(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	// Insert or update providers
	stmt, err := db.Prepare(`
		INSERT INTO providers (
			provider_id, last_seen, ask_price_per_gib_epoch,
			min_piece_size, max_piece_size, verified_deals_supported,
			reputation_score, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(provider_id) DO UPDATE SET
			last_seen = excluded.last_seen,
			ask_price_per_gib_epoch = excluded.ask_price_per_gib_epoch,
			min_piece_size = excluded.min_piece_size,
			max_piece_size = excluded.max_piece_size,
			verified_deals_supported = excluded.verified_deals_supported,
			reputation_score = excluded.reputation_score,
			updated_at = excluded.updated_at
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, p := range providers {
		_, err := stmt.Exec(
			p.ID, p.LastSeen, p.AskPricePerGibEpoch,
			p.MinPieceSize, p.MaxPieceSize, p.VerifiedDealsSupported,
			p.ReputationScore, p.CreatedAt, p.UpdatedAt,
		)
		if err != nil {
			return fmt.Errorf("failed to save provider %s: %w", p.ID, err)
		}
	}

	return nil
}

// loadProviders loads providers from the database (for testing)
func loadProviders(dbPath string) ([]Provider, error) {
	db, err := database.OpenDatabase(dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()

	rows, err := db.Query(`
		SELECT provider_id, last_seen, ask_price_per_gib_epoch,
			   min_piece_size, max_piece_size, verified_deals_supported,
			   reputation_score, created_at, updated_at
		FROM providers
		ORDER BY reputation_score DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var providers []Provider
	for rows.Next() {
		var p Provider
		var lastSeen, createdAt, updatedAt string

		err := rows.Scan(
			&p.ID, &lastSeen, &p.AskPricePerGibEpoch,
			&p.MinPieceSize, &p.MaxPieceSize, &p.VerifiedDealsSupported,
			&p.ReputationScore, &createdAt, &updatedAt,
		)
		if err != nil {
			return nil, err
		}

		// Parse timestamps
		p.LastSeen, _ = time.Parse(time.RFC3339, lastSeen)
		p.CreatedAt, _ = time.Parse(time.RFC3339, createdAt)
		p.UpdatedAt, _ = time.Parse(time.RFC3339, updatedAt)

		providers = append(providers, p)
	}

	return providers, nil
}
