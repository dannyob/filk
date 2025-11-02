package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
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
			&cli.IntFlag{
				Name:    "number",
				Aliases: []string{"n"},
				Usage:   "Number of SPs to return",
				Value:   5,
			},
			&cli.Float64Flag{
				Name:  "max-price",
				Usage: "Maximum ask price per GiB per epoch (FIL)",
				Value: 0.0000001,
			},
			&cli.BoolFlag{
				Name:  "mock",
				Usage: "Use mock data for testing",
				Value: false,
			},
			&cli.StringFlag{
				Name:  "config",
				Usage: "Path to config file",
				Value: "",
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
	fmt.Fprintf(os.Stderr, "🔍 Discovering Filecoin storage providers...\n\n")

	// Load config
	cfg, err := config.LoadConfig(c.String("config"))
	if err != nil {
		cfg = &config.Config{}
		cfg.Singularity.Database = os.Getenv("SINGULARITY_DB")
		if cfg.Singularity.Database == "" {
			cfg.Singularity.Database = "singularity.db"
		}
	}

	// Parse flags
	numSPs := c.Int("number")
	maxPrice := c.Float64("max-price")
	useMock := c.Bool("mock")

	fmt.Fprintf(os.Stderr, "Configuration:\n")
	fmt.Fprintf(os.Stderr, "  Number: %d\n", numSPs)
	fmt.Fprintf(os.Stderr, "  Max price: %.10f FIL/GiB/epoch\n", maxPrice)
	fmt.Fprintf(os.Stderr, "\n")

	// Open database
	dbPath := cfg.Singularity.Database + ".filtools"
	db, err := database.OpenDatabase(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Stage 1: Check pool
	fmt.Fprintf(os.Stderr, "📋 Stage 1: Checking pool\n")
	available, err := database.CountAvailableSPs(db, maxPrice)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "  Available: %d candidates\n", available)

	needRefill := available < numSPs

	// Stage 2: Refill if needed
	if needRefill {
		fmt.Fprintf(os.Stderr, "\n🔄 Stage 2: Refilling pool\n")

		if useMock {
			// Seed with mock data
			fmt.Fprintf(os.Stderr, "  [Mock] Seeding pool with test data\n")
			if err := seedMockPool(db); err != nil {
				return err
			}
		} else {
			// TODO: implement real crawl in next task
			return fmt.Errorf("crawling not yet implemented - use --mock for testing")
		}

		fmt.Fprintf(os.Stderr, "  ✓ Pool refilled\n")
	}

	// Stage 3: Output
	fmt.Fprintf(os.Stderr, "\n✅ Stage 3: Selecting SPs\n")
	sps, err := database.GetAvailableSPs(db, numSPs, maxPrice)
	if err != nil {
		return err
	}

	if len(sps) == 0 {
		return fmt.Errorf("no SPs available")
	}

	fmt.Fprintf(os.Stderr, "  Selected: %d SPs\n\n", len(sps))

	// Output to stdout
	fmt.Println(strings.Join(sps, ","))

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
