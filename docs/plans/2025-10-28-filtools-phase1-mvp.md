# FilTools Phase 1 MVP Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build foundational infrastructure and first 3 tools: fil-make-car, fil-find-sp, fil-make-deal (basic mode)

**Architecture:** Standalone Go binaries sharing Singularity's database, using WAL mode for concurrency. Each tool is independent but shares common packages for config, database access, and Singularity API integration.

**Tech Stack:** Go 1.24, SQLite (modernc.org/sqlite), urfave/cli/v2, Singularity API client

**Prerequisites:** Singularity daemon running with initialized database

---

## Phase 1: Foundation

### Task 1: Project Structure

**Files:**
- Create: `filtools/go.mod`
- Create: `filtools/cmd/README.md`
- Create: `filtools/pkg/README.md`

**Step 1: Create filtools directory structure**

```bash
mkdir -p filtools/cmd filtools/pkg filtools/migrations
```

**Step 2: Initialize Go module**

```bash
cd filtools
go mod init github.com/data-preservation-programs/singularity/filtools
```

**Step 3: Create placeholder READMEs**

Create `filtools/cmd/README.md`:
```markdown
# FilTools Commands

Unix-style tools for Filecoin onboarding:
- fil-make-car - Create CAR files
- fil-find-sp - Discover storage providers
- fil-make-deal - Create deals with SPs
- fil-check-retrievability - Verify retrievals
- fil-status - Monitor system
- fil-get - Retrieve by CID
```

Create `filtools/pkg/README.md`:
```markdown
# FilTools Shared Packages

Shared libraries for FilTools:
- config - Configuration loading
- database - Database access with WAL mode
- singularity - Singularity API client
```

**Step 4: Commit**

```bash
git add filtools/
git commit -m "feat(filtools): initialize project structure

Create filtools/ subdirectory with Go module

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

### Task 2: Database Package

**Files:**
- Create: `filtools/pkg/database/db.go`
- Create: `filtools/pkg/database/db_test.go`
- Create: `filtools/pkg/database/models.go`

**Step 1: Write test for database connection**

Create `filtools/pkg/database/db_test.go`:
```go
package database

import (
	"os"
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
```

**Step 2: Run test to verify it fails**

```bash
cd filtools
go test ./pkg/database/
```

Expected: FAIL - package database not found

**Step 3: Implement minimal database package**

Create `filtools/pkg/database/db.go`:
```go
package database

import (
	"database/sql"
	_ "modernc.org/sqlite"
)

// OpenDatabase opens a SQLite database with WAL mode and creates tables
func OpenDatabase(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// Enable WAL mode for concurrency
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA temp_store=MEMORY",
	}

	for _, pragma := range pragmas {
		if _, err := db.Exec(pragma); err != nil {
			db.Close()
			return nil, err
		}
	}

	// Create FilTools tables if they don't exist
	if err := createTables(db); err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS providers (
		provider_id TEXT PRIMARY KEY,
		last_seen TIMESTAMP,
		ask_price_per_gib_epoch REAL,
		min_piece_size INTEGER,
		max_piece_size INTEGER,
		verified_deals_supported BOOLEAN,
		ping_success_count INTEGER DEFAULT 0,
		ping_fail_count INTEGER DEFAULT 0,
		last_deal_success TIMESTAMP,
		reputation_score REAL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_providers_reputation ON providers(reputation_score DESC);
	CREATE INDEX IF NOT EXISTS idx_providers_last_seen ON providers(last_seen DESC);

	CREATE TABLE IF NOT EXISTS retrieval_checks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		deal_id INTEGER NOT NULL,
		provider_id TEXT NOT NULL,
		checked_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		success BOOLEAN NOT NULL,
		sample_size INTEGER,
		success_count INTEGER,
		ttfb_ms INTEGER,
		avg_speed_mbps REAL,
		error_message TEXT
	);

	CREATE INDEX IF NOT EXISTS idx_retrieval_checks_deal ON retrieval_checks(deal_id);
	CREATE INDEX IF NOT EXISTS idx_retrieval_checks_provider ON retrieval_checks(provider_id);

	CREATE TABLE IF NOT EXISTS deal_operations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		car_file TEXT NOT NULL,
		piece_cid TEXT NOT NULL,
		provider_id TEXT NOT NULL,
		state TEXT NOT NULL,
		progress REAL,
		upload_rate_mbps REAL,
		started_at TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		completed_at TIMESTAMP,
		error_message TEXT,
		daemon_pid INTEGER
	);

	CREATE INDEX IF NOT EXISTS idx_deal_ops_car ON deal_operations(car_file);
	CREATE INDEX IF NOT EXISTS idx_deal_ops_state ON deal_operations(state);
	`

	_, err := db.Exec(schema)
	return err
}
```

**Step 4: Add dependency**

```bash
go get modernc.org/sqlite
go mod tidy
```

**Step 5: Run test to verify it passes**

```bash
go test ./pkg/database/ -v
```

Expected: PASS

**Step 6: Commit**

```bash
git add filtools/pkg/database/
git add filtools/go.mod filtools/go.sum
git commit -m "feat(filtools): add database package with WAL mode

Create FilTools tables: providers, retrieval_checks, deal_operations

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

### Task 3: Configuration Package

**Files:**
- Create: `filtools/pkg/config/config.go`
- Create: `filtools/pkg/config/config_test.go`

**Step 1: Write test for config loading**

Create `filtools/pkg/config/config_test.go`:
```go
package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig_FromFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	// Write test config
	content := `
[singularity]
database = "/test/path/singularity.db"
api_url = "http://localhost:9090"

[lotus]
api = "https://api.node.glif.io/rpc/v1"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if cfg.Singularity.Database != "/test/path/singularity.db" {
		t.Errorf("expected database=/test/path/singularity.db, got %s", cfg.Singularity.Database)
	}

	if cfg.Singularity.APIURL != "http://localhost:9090" {
		t.Errorf("expected api_url=http://localhost:9090, got %s", cfg.Singularity.APIURL)
	}
}

func TestLoadConfig_Defaults(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	// Write minimal config
	content := `
[singularity]
database = "/test/singularity.db"
`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Check defaults
	if cfg.Singularity.APIURL != "http://localhost:9090" {
		t.Errorf("expected default api_url, got %s", cfg.Singularity.APIURL)
	}

	if cfg.Lotus.API != "https://api.node.glif.io/rpc/v1" {
		t.Errorf("expected default lotus api, got %s", cfg.Lotus.API)
	}

	if cfg.Crawler.MinProviders != 10 {
		t.Errorf("expected default min_providers=10, got %d", cfg.Crawler.MinProviders)
	}
}
```

**Step 2: Run test to verify it fails**

```bash
go test ./pkg/config/
```

Expected: FAIL - package not found

**Step 3: Implement minimal config package**

Create `filtools/pkg/config/config.go`:
```go
package config

import (
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Config struct {
	Singularity SingularityConfig
	Lotus       LotusConfig
	Crawler     CrawlerConfig
	Retrieval   RetrievalConfig
	Deal        DealConfig
}

type SingularityConfig struct {
	Database   string `toml:"database"`
	APIURL     string `toml:"api_url"`
	APITimeout int    `toml:"api_timeout_seconds"`
}

type LotusConfig struct {
	API     string `toml:"api"`
	Token   string `toml:"token"`
	Timeout int    `toml:"timeout_seconds"`
}

type CrawlerConfig struct {
	MinProviders           int     `toml:"min_providers"`
	MaxAskPricePerGibEpoch float64 `toml:"max_ask_price_per_gib_epoch"`
	PieceSizeMin           int64   `toml:"piece_size_min"`
	PieceSizeMax           int64   `toml:"piece_size_max"`
}

type RetrievalConfig struct {
	SampleSize         int     `toml:"sample_size"`
	TimeoutSeconds     int     `toml:"timeout_seconds"`
	MinSuccessRate     float64 `toml:"min_success_rate"`
	CheckLookbackHours int     `toml:"check_lookback_hours"`
}

type DealConfig struct {
	DefaultCount    int    `toml:"default_count"`
	MinHealthy      int    `toml:"min_healthy"`
	DefaultDuration string `toml:"default_duration"`
	DefaultVerified bool   `toml:"default_verified"`
}

// LoadConfig loads configuration from file with defaults
func LoadConfig(path string) (*Config, error) {
	cfg := &Config{
		Singularity: SingularityConfig{
			APIURL:     "http://localhost:9090",
			APITimeout: 30,
		},
		Lotus: LotusConfig{
			API:     "https://api.node.glif.io/rpc/v1",
			Timeout: 60,
		},
		Crawler: CrawlerConfig{
			MinProviders:           10,
			MaxAskPricePerGibEpoch: 0.0000001,
			PieceSizeMin:           34359738368, // 32 GiB
			PieceSizeMax:           34359738368,
		},
		Retrieval: RetrievalConfig{
			SampleSize:         5,
			TimeoutSeconds:     60,
			MinSuccessRate:     0.8,
			CheckLookbackHours: 24,
		},
		Deal: DealConfig{
			DefaultCount:    3,
			MinHealthy:      2,
			DefaultDuration: "180d",
			DefaultVerified: false,
		},
	}

	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// DefaultConfigPath returns the default config file location
func DefaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".filtools", "config.toml")
}
```

**Step 4: Add dependency**

```bash
go get github.com/BurntSushi/toml
go mod tidy
```

**Step 5: Run test to verify it passes**

```bash
go test ./pkg/config/ -v
```

Expected: PASS

**Step 6: Commit**

```bash
git add filtools/pkg/config/
git add filtools/go.mod filtools/go.sum
git commit -m "feat(filtools): add configuration package

Support TOML config with sensible defaults

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Phase 2: First Tool - fil-make-car

### Task 4: fil-make-car CLI Structure

**Files:**
- Create: `filtools/cmd/fil-make-car/main.go`

**Step 1: Write basic CLI test**

Since this is a CLI tool, we'll test by building and running:

Create `filtools/cmd/fil-make-car/main_test.go`:
```go
package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestCLI_HelpFlag(t *testing.T) {
	// Build the binary
	cmd := exec.Command("go", "build", "-o", "fil-make-car-test")
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build: %v", err)
	}
	defer exec.Command("rm", "fil-make-car-test").Run()

	// Run with --help
	cmd = exec.Command("./fil-make-car-test", "--help")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to run: %v", err)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "fil-make-car") {
		t.Errorf("expected help text to contain 'fil-make-car'")
	}

	if !strings.Contains(outputStr, "Create CAR files from directories") {
		t.Errorf("expected help text to contain description")
	}
}
```

**Step 2: Run test to verify it fails**

```bash
cd filtools/cmd/fil-make-car
go test .
```

Expected: FAIL - no main.go file

**Step 3: Implement minimal CLI**

Create `filtools/cmd/fil-make-car/main.go`:
```go
package main

import (
	"fmt"
	"os"

	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:  "fil-make-car",
		Usage: "Create CAR files from directories with proper UnixFS structure",
		Description: `Creates Content Addressable aRchive (CAR) files from local directories.
Each file is individually addressable by its CID when stored on Filecoin.`,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output CAR file name",
			},
			&cli.Int64Flag{
				Name:  "piece-size",
				Usage: "Target piece size in bytes",
				Value: 34359738368, // 32 GiB default
			},
			&cli.BoolFlag{
				Name:  "dag",
				Usage: "Generate UnixFS directory DAG",
				Value: true,
			},
		},
		Action: func(c *cli.Context) error {
			if c.NArg() == 0 {
				return fmt.Errorf("missing required argument: path")
			}

			path := c.Args().First()
			fmt.Printf("Would create CAR from: %s\n", path)
			fmt.Printf("Output: %s\n", c.String("output"))
			fmt.Printf("Piece size: %d\n", c.Int64("piece-size"))

			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
```

**Step 4: Add dependency**

```bash
cd ../..  # back to filtools/
go get github.com/urfave/cli/v2
go mod tidy
```

**Step 5: Run test to verify it passes**

```bash
cd cmd/fil-make-car
go test . -v
```

Expected: PASS

**Step 6: Test manually**

```bash
go run main.go --help
go run main.go /tmp/test
```

**Step 7: Commit**

```bash
cd ../..
git add cmd/fil-make-car/
git add go.mod go.sum
git commit -m "feat(filtools): add fil-make-car CLI skeleton

Basic CLI structure with flags for output, piece-size, dag

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

### Task 5: Integrate with Singularity Pack

**Files:**
- Modify: `filtools/cmd/fil-make-car/main.go`

**Step 1: Write integration test**

Add to `filtools/cmd/fil-make-car/main_test.go`:
```go
func TestCreateCAR_Integration(t *testing.T) {
	// Skip if Singularity database not available
	dbPath := os.Getenv("SINGULARITY_DB")
	if dbPath == "" {
		t.Skip("SINGULARITY_DB not set, skipping integration test")
	}

	// Create test directory with file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		t.Fatal(err)
	}

	// Run fil-make-car
	cmd := exec.Command("go", "run", "main.go",
		"-o", filepath.Join(tmpDir, "output.car"),
		tmpDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to run: %v\n%s", err, output)
	}

	// Verify CAR was created
	carPath := filepath.Join(tmpDir, "output.car")
	if _, err := os.Stat(carPath); os.IsNotExist(err) {
		t.Errorf("CAR file not created at %s", carPath)
	}
}
```

**Step 2: Run test to verify it fails**

```bash
export SINGULARITY_DB=../../singularity.db
go test . -v -run TestCreateCAR_Integration
```

Expected: FAIL - CAR not created

**Step 3: Implement CAR creation using Singularity**

Modify `filtools/cmd/fil-make-car/main.go`:

```go
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/data-preservation-programs/singularity/pack"
	"github.com/data-preservation-programs/singularity/scan"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:  "fil-make-car",
		Usage: "Create CAR files from directories with proper UnixFS structure",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Output CAR file name",
			},
			&cli.Int64Flag{
				Name:  "piece-size",
				Usage: "Target piece size in bytes",
				Value: 34359738368,
			},
			&cli.BoolFlag{
				Name:  "dag",
				Usage: "Generate UnixFS directory DAG",
				Value: true,
			},
		},
		Action: runMakeCAR,
	}

	if err := app.Run(os.Args); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runMakeCAR(c *cli.Context) error {
	if c.NArg() == 0 {
		return fmt.Errorf("missing required argument: path")
	}

	sourcePath := c.Args().First()
	outputPath := c.String("output")
	if outputPath == "" {
		// Default: source directory name + .car
		baseName := filepath.Base(sourcePath)
		outputPath = baseName + ".car"
	}

	pieceSize := c.Int64("piece-size")

	fmt.Printf("📦 Scanning directory...\n")
	fmt.Printf("   Source: %s\n", sourcePath)

	// Use Singularity's scan package
	ctx := context.Background()
	scanner := scan.NewScanner(sourcePath)
	files, err := scanner.Scan(ctx)
	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	fmt.Printf("   Found: %d files\n", len(files))

	fmt.Printf("\n🔨 Creating CAR file...\n")
	fmt.Printf("   Output: %s\n", outputPath)
	fmt.Printf("   Piece size: %d bytes\n", pieceSize)

	// Use Singularity's pack package
	packer := pack.NewPacker(pieceSize)
	if err := packer.Pack(ctx, files, outputPath); err != nil {
		return fmt.Errorf("pack failed: %w", err)
	}

	fmt.Printf("\n✅ CAR file created successfully\n")

	return nil
}
```

**Step 4: Run test to verify it passes**

```bash
export SINGULARITY_DB=../../singularity.db
go test . -v -run TestCreateCAR_Integration
```

Expected: PASS

**Step 5: Manual test**

```bash
mkdir -p /tmp/test-data
echo "test" > /tmp/test-data/file1.txt
go run main.go -o /tmp/test.car /tmp/test-data
ls -lh /tmp/test.car
```

**Step 6: Commit**

```bash
cd ../..
git add cmd/fil-make-car/
git commit -m "feat(filtools): implement CAR creation in fil-make-car

Use Singularity's scan and pack packages

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Phase 3: Second Tool - fil-find-sp

**NOTE**: Given the complexity and scope, I'll create the plan structure for the remaining tools but at a higher level. The implementation agent can break these down further using the same TDD pattern.

### Task 6: fil-find-sp CLI and Lotus Integration

**Summary**: Create fil-find-sp tool that queries Lotus market actor, queries providers via Boost protocol, stores in database.

**Key Steps**:
1. Create CLI structure with flags (--size, --max-price, --count, --crawl-only)
2. Add Lotus API client wrapper in `pkg/lotus/client.go`
3. Implement provider crawling logic
4. Store results in `providers` table
5. Add reputation scoring
6. Test with real Lotus API (or mock)

**Files**:
- `cmd/fil-find-sp/main.go`
- `pkg/lotus/client.go`
- `pkg/crawler/crawler.go`

---

### Task 7: fil-make-deal Basic Mode

**Summary**: Create fil-make-deal tool that creates Singularity schedules via API.

**Key Steps**:
1. Create CLI structure
2. Read CAR metadata from database
3. Query `providers` table for ranked SPs
4. Call Singularity API `POST /deal/schedule` for each provider
5. Track in `deal_operations` table
6. Test integration with Singularity API

**Files**:
- `cmd/fil-make-deal/main.go`
- `pkg/singularity/client.go` (API wrapper)

---

## Testing Strategy

**Unit Tests**: Every function in pkg/ must have test coverage

**Integration Tests**: Require actual Singularity daemon running
- Mark with: `if os.Getenv("INTEGRATION_TESTS") == "" { t.Skip() }`

**Manual Testing**: Before each commit:
```bash
# Test the actual workflow
./fil-make-car -o test.car /path/to/data
./fil-find-sp --size 32GiB --count 3
./fil-make-deal --sp f01234,f05678 test.car
```

---

## Commit Messages

Follow this format:
```
feat(filtools): <what>

<why - one line>

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
```

---

## Next Steps After MVP

Once Tasks 1-7 are complete, create separate plan for:
- Phase 2: fil-check-retrievability (Lassie integration)
- Phase 3: fil-status (snapshot mode, then TUI)
- Phase 4: fil-get (CID retrieval)
- Phase 5: Advanced features (daemon mode, repair, etc.)

---

## Reference Documentation

See `docs/plans/2025-10-28-filtools-unix-design.md` for complete design.

Key Singularity packages to reference:
- `pack/` - CAR generation
- `scan/` - File scanning
- `database/` - Database utilities
- `api/` - REST API server (for integration)

---

## Dependencies

```bash
# Core
go get github.com/urfave/cli/v2
go get modernc.org/sqlite
go get github.com/BurntSushi/toml

# Singularity integration
# (already in parent go.mod, can import directly)

# Lotus API
go get github.com/filecoin-project/lotus/api
```
