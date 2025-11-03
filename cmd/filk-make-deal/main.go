package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/dannyob/filk/pkg/config"
	"github.com/dannyob/filk/pkg/database"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:      "filk-make-deal",
		Usage:     "Create storage deals with Filecoin providers",
		ArgsUsage: "[options] <car-file>",
		Description: `Creates storage deals by proposing CAR files to storage providers.
Queries the provider database to select the best providers based on reputation,
then proposes deals via the Singularity API.

Basic Mode (Phase 1):
- Reads CAR file metadata from database
- Selects providers from database (populated by filk-find-sp)
- Creates deal schedules via Singularity API
- Tracks operations in database

Examples:
  filk-make-deal mydata.car
  filk-make-deal --count 5 --verified mydata.car
  filk-make-deal --provider f01234,f05678 mydata.car`,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to config file",
				Value: func() string {
					path, _ := config.DefaultConfigPath()
					return path
				}(),
			},
			&cli.IntFlag{
				Name:    "count",
				Aliases: []string{"n"},
				Usage:   "Number of deals to create",
				Value:   3,
			},
			&cli.StringFlag{
				Name:  "duration",
				Usage: "Deal duration (e.g., 180d, 518400 epochs)",
				Value: "180d",
			},
			&cli.BoolFlag{
				Name:  "verified",
				Usage: "Create verified deals (Fil+ datacap)",
				Value: false,
			},
			&cli.StringFlag{
				Name:  "provider",
				Usage: "Specific provider ID(s) (comma-separated, e.g., f01234,f05678)",
			},
			&cli.BoolFlag{
				Name:  "mock",
				Usage: "Use mock mode (no actual deal proposals)",
				Value: false,
			},
		},
		Action: runMakeDeal,
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runMakeDeal(c *cli.Context) error {
	if c.NArg() == 0 {
		return fmt.Errorf("missing required argument: CAR file path")
	}

	carFile := c.Args().First()
	count := c.Int("count")
	duration := c.String("duration")
	verified := c.Bool("verified")
	providerArg := c.String("provider")
	useMock := c.Bool("mock")

	fmt.Printf("📦 Preparing to create storage deals...\n\n")
	fmt.Printf("Configuration:\n")
	fmt.Printf("  CAR file: %s\n", carFile)
	fmt.Printf("  Deal count: %d\n", count)
	fmt.Printf("  Duration: %s\n", duration)
	fmt.Printf("  Verified: %v\n", verified)
	if useMock {
		fmt.Printf("  Mode: MOCK (no actual proposals)\n")
	}
	fmt.Printf("\n")

	// Verify CAR file exists
	if _, err := os.Stat(carFile); os.IsNotExist(err) {
		return fmt.Errorf("CAR file not found: %s", carFile)
	}

	// Load config
	cfg, err := config.LoadConfig(c.String("config"))
	if err != nil {
		// If config doesn't exist, use defaults
		cfg = &config.Config{}
		cfg.Singularity.Database = os.Getenv("SINGULARITY_DB")
		if cfg.Singularity.Database == "" {
			cfg.Singularity.Database = "singularity.db"
		}
		cfg.Singularity.APIURL = "http://localhost:9090"
	}

	// FilTools database is Singularity DB + .filtools
	filToolsDB := cfg.Singularity.Database + ".filtools"

	ctx := context.Background()

	// Step 1: Extract CAR metadata (PieceCID and size)
	fmt.Printf("🔍 Extracting CAR metadata...\n")
	pieceCID, pieceSize, err := extractCarMetadata(carFile, cfg.Singularity.Database)
	if err != nil {
		return fmt.Errorf("failed to extract CAR metadata: %w", err)
	}
	fmt.Printf("  Piece CID: %s\n", pieceCID)
	fmt.Printf("  Piece size: %d bytes\n\n", pieceSize)

	// Step 2: Select providers (stdin > explicit > query pool)
	var providerIDs []string
	var providers []Provider

	// Try reading from stdin if it's piped
	stdinUsed := false
	if !isTerminal(os.Stdin) {
		fmt.Printf("📋 Reading providers from stdin...\n")
		var stdinErr error
		providerIDs, stdinErr = readProvidersFromStdin()
		if stdinErr == nil && len(providerIDs) > 0 {
			fmt.Printf("  Received %d providers\n\n", len(providerIDs))
			stdinUsed = true
		}
	}

	if !stdinUsed && providerArg != "" {
		// Use specified providers
		fmt.Printf("📋 Using specified providers: %s\n\n", providerArg)
		providerIDs = strings.Split(providerArg, ",")
		for i := range providerIDs {
			providerIDs[i] = strings.TrimSpace(providerIDs[i])
		}
	} else if !stdinUsed {
		// Query from pool
		fmt.Printf("📋 Selecting providers from pool...\n")
		db, err := openFilToolsDB(filToolsDB)
		if err != nil {
			return fmt.Errorf("failed to open database: %w", err)
		}

		providerIDs, err = loadProvidersFromPool(db, count)
		db.Close()
		if err != nil {
			return fmt.Errorf("failed to load providers: %w", err)
		}
		fmt.Printf("  Selected %d providers\n\n", len(providerIDs))
	}

	if len(providerIDs) == 0 {
		return fmt.Errorf("no providers available")
	}

	// Convert IDs to Provider structs for compatibility
	for _, id := range providerIDs {
		providers = append(providers, Provider{
			ID:                     id,
			ReputationScore:        0.5,
			VerifiedDealsSupported: true,
		})
	}

	// Step 3: Convert duration to epochs
	durationEpochs, err := parseDuration(duration)
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}

	// Step 4: Create deals
	fmt.Printf("💼 Creating deals...\n")

	// Open database once
	db, err := openFilToolsDB(filToolsDB)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	successCount := 0
	for i, provider := range providers {
		if i >= count {
			break
		}

		fmt.Printf("  [%d/%d] Provider: %s\n", i+1, count, provider.ID)

		// Mark SP as in_use
		if err := database.MarkSPInUse(db, provider.ID); err != nil {
			fmt.Printf("    ⚠️  Failed to mark in_use: %v\n", err)
			continue
		}

		deal := DealProposal{
			CarFile:    carFile,
			PieceCID:   pieceCID,
			PieceSize:  pieceSize,
			ProviderID: provider.ID,
			Duration:   durationEpochs,
			Verified:   verified,
		}

		// Propose deal
		err := proposeDeal(ctx, deal, useMock)

		if err != nil {
			// Mark failure
			if dbErr := database.MarkSPDealFailure(db, provider.ID, err.Error()); dbErr != nil {
				fmt.Printf("    ⚠️  Failed to update status: %v\n", dbErr)
			}

			// Log to deals table
			if dbErr := database.LogDeal(db, provider.ID, carFile, pieceCID, false, err.Error()); dbErr != nil {
				fmt.Printf("    ⚠️  Failed to log deal: %v\n", dbErr)
			}

			fmt.Printf("    ❌ Failed: %v\n", err)
			continue
		}

		// Mark success
		if err := database.MarkSPDealSuccess(db, provider.ID); err != nil {
			fmt.Printf("    ⚠️  Failed to update status: %v\n", err)
		}

		// Log to deals table
		if err := database.LogDeal(db, provider.ID, carFile, pieceCID, true, ""); err != nil {
			fmt.Printf("    ⚠️  Failed to log deal: %v\n", err)
		}

		fmt.Printf("    ✅ Success\n")
		successCount++
	}

	fmt.Printf("\n✅ Created %d/%d deals successfully\n", successCount, count)
	fmt.Printf("\nUse filk-status to monitor deal progress\n")

	return nil
}

// parseDuration converts duration string to epochs
// Examples: "180d" -> 518400, "518400" -> 518400
func parseDuration(duration string) (int32, error) {
	// Remove whitespace
	duration = strings.TrimSpace(duration)

	// Check if it ends with 'd' (days)
	if strings.HasSuffix(duration, "d") {
		// Parse days
		daysStr := strings.TrimSuffix(duration, "d")
		var days int
		if _, err := fmt.Sscanf(daysStr, "%d", &days); err != nil {
			return 0, fmt.Errorf("invalid duration format: %s", duration)
		}
		// Convert days to epochs (1 epoch = 30 seconds, 1 day = 2880 epochs)
		epochs := days * 2880
		return int32(epochs), nil
	}

	// Otherwise, parse as epochs directly
	var epochs int
	if _, err := fmt.Sscanf(duration, "%d", &epochs); err != nil {
		return 0, fmt.Errorf("invalid duration format: %s", duration)
	}

	return int32(epochs), nil
}
