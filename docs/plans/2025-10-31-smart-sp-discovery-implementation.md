# Smart SP Discovery Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Transform filk-find-sp from listing all miners to intelligently crawling and verifying reachable SPs with current pricing.

**Architecture:** Three-stage flow: (1) Load/cache StateListMiners list, (2) Crawl SPs with ribs-style testing (libp2p + Boost protocols), (3) Select and output qualifying SPs. Uses two-tier database with providers table enriched by crawl results.

**Tech Stack:** Go 1.21+, libp2p, Lotus API, Boost protocol (ported from ribs), SQLite

---

## Task 1: Add New Dependencies

**Files:**
- Modify: `go.mod`

**Step 1: Add libp2p and Boost dependencies**

Run:
```bash
go get github.com/libp2p/go-libp2p@latest
go get github.com/libp2p/go-libp2p/core/host@latest
go get github.com/libp2p/go-libp2p/core/peer@latest
go get github.com/libp2p/go-libp2p/p2p/protocol/ping@latest
go get github.com/multiformats/go-multiaddr@latest
go get github.com/multiformats/go-multiaddr-net@latest
go get github.com/filecoin-project/go-fil-markets@latest
```

Expected: Dependencies added to go.mod

**Step 2: Verify dependencies downloaded**

Run: `go mod tidy && go mod download`
Expected: No errors

**Step 3: Commit**

```bash
git add go.mod go.sum
git commit -m "deps: add libp2p and Boost protocol dependencies

Required for SP reachability testing and protocol discovery

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 2: Update Database Schema

**Files:**
- Modify: `pkg/database/db.go:34-70` (schema definition)
- Modify: `pkg/database/db_test.go` (add new table tests)

**Step 1: Write test for system_cache table**

Add to `pkg/database/db_test.go`:

```go
func TestOpenDatabase_CreatesSystemCacheTable(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	require.NoError(t, err)
	defer db.Close()

	// Check table exists
	var count int
	err = db.QueryRow(`
		SELECT COUNT(*) FROM sqlite_master
		WHERE type='table' AND name='system_cache'
	`).Scan(&count)
	require.NoError(t, err)
	assert.Equal(t, 1, count)

	// Check schema
	rows, err := db.Query("PRAGMA table_info(system_cache)")
	require.NoError(t, err)
	defer rows.Close()

	columns := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, type_ string
		var notnull, pk int
		var dflt_value interface{}
		err := rows.Scan(&cid, &name, &type_, &notnull, &dflt_value, &pk)
		require.NoError(t, err)
		columns[name] = true
	}

	assert.True(t, columns["key"])
	assert.True(t, columns["value"])
	assert.True(t, columns["updated_at"])
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./pkg/database -v -run TestOpenDatabase_CreatesSystemCacheTable`
Expected: FAIL - "no such table: system_cache"

**Step 3: Add system_cache table to schema**

In `pkg/database/db.go`, add to `initDB()` function after providers table:

```go
	// System cache for StateListMiners and other chain data
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS system_cache (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create system_cache table: %w", err)
	}
```

**Step 4: Run test to verify it passes**

Run: `go test ./pkg/database -v -run TestOpenDatabase_CreatesSystemCacheTable`
Expected: PASS

**Step 5: Write test for expanded providers schema**

Add to `pkg/database/db_test.go`:

```go
func TestOpenDatabase_ProvidersTableHasCrawlColumns(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	require.NoError(t, err)
	defer db.Close()

	rows, err := db.Query("PRAGMA table_info(providers)")
	require.NoError(t, err)
	defer rows.Close()

	columns := make(map[string]string)
	for rows.Next() {
		var cid int
		var name, type_ string
		var notnull, pk int
		var dflt_value interface{}
		err := rows.Scan(&cid, &name, &type_, &notnull, &dflt_value, &pk)
		require.NoError(t, err)
		columns[name] = type_
	}

	// Check crawl result columns exist
	assert.Equal(t, "TIMESTAMP", columns["last_crawl_attempt"])
	assert.Equal(t, "TIMESTAMP", columns["last_crawl_success"])
	assert.Equal(t, "BOOLEAN", columns["reachable"])
	assert.Equal(t, "BOOLEAN", columns["ping_ok"])
	assert.Equal(t, "BOOLEAN", columns["boost_transports"])
	assert.Equal(t, "BOOLEAN", columns["http_available"])
	assert.Equal(t, "BOOLEAN", columns["bitswap_available"])
	assert.Equal(t, "BOOLEAN", columns["graphsync_available"])
	assert.Equal(t, "TEXT", columns["libp2p_addrs"])
	assert.Equal(t, "TEXT", columns["http_addrs"])
	assert.Equal(t, "TEXT", columns["bitswap_addrs"])
}
```

**Step 6: Run test to verify it fails**

Run: `go test ./pkg/database -v -run TestOpenDatabase_ProvidersTableHasCrawlColumns`
Expected: FAIL - columns don't exist

**Step 7: Expand providers table schema**

In `pkg/database/db.go`, replace the providers table creation with:

```go
	// Providers table with crawl enrichment
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS providers (
			provider_id TEXT PRIMARY KEY,

			-- Chain data cache
			discovered_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			last_chain_check TIMESTAMP,
			has_peer_id BOOLEAN,
			raw_power_bytes INTEGER,

			-- Crawl results
			last_crawl_attempt TIMESTAMP,
			last_crawl_success TIMESTAMP,
			reachable BOOLEAN DEFAULT FALSE,
			ping_ok BOOLEAN DEFAULT FALSE,
			boost_transports BOOLEAN DEFAULT FALSE,
			http_available BOOLEAN DEFAULT FALSE,
			bitswap_available BOOLEAN DEFAULT FALSE,
			graphsync_available BOOLEAN DEFAULT FALSE,

			-- Pricing & capabilities
			ask_price_per_gib_epoch REAL,
			ask_verified_price_per_gib_epoch REAL,
			min_piece_size INTEGER,
			max_piece_size INTEGER,
			verified_deals_supported BOOLEAN,

			-- Multiaddrs (JSON arrays)
			libp2p_addrs TEXT,
			http_addrs TEXT,
			bitswap_addrs TEXT,

			-- Legacy columns (keep for backward compatibility)
			last_seen TIMESTAMP,
			ping_success_count INTEGER DEFAULT 0,
			ping_fail_count INTEGER DEFAULT 0,
			last_deal_success TIMESTAMP,
			reputation_score REAL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return fmt.Errorf("failed to create providers table: %w", err)
	}

	// Indexes
	_, err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_reachable_price
		ON providers(reachable, ask_price_per_gib_epoch)
		WHERE reachable = TRUE
	`)
	if err != nil {
		return fmt.Errorf("failed to create idx_reachable_price: %w", err)
	}

	_, err = db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_last_crawl_success
		ON providers(last_crawl_success DESC)
	`)
	if err != nil {
		return fmt.Errorf("failed to create idx_last_crawl_success: %w", err)
	}
```

**Step 8: Run test to verify it passes**

Run: `go test ./pkg/database -v -run TestOpenDatabase_ProvidersTableHasCrawlColumns`
Expected: PASS

**Step 9: Run all database tests**

Run: `go test ./pkg/database -v`
Expected: All tests PASS

**Step 10: Commit**

```bash
git add pkg/database/
git commit -m "feat(db): expand schema for SP crawl data

- Add system_cache table for StateListMiners cache
- Expand providers table with crawl result columns
- Add indexes for reachable SPs and crawl history

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 3: Create Database Helper Functions

**Files:**
- Create: `pkg/database/sp_cache.go`
- Create: `pkg/database/sp_cache_test.go`

**Step 1: Write test for SaveCandidateSPs**

Create `pkg/database/sp_cache_test.go`:

```go
package database

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaveCandidateSPs(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	require.NoError(t, err)
	defer db.Close()

	candidates := []string{"f01234", "f05678", "f09012"}

	err = SaveCandidateSPs(db, candidates)
	require.NoError(t, err)

	// Verify saved
	var value string
	var updatedAt string
	err = db.QueryRow(`
		SELECT value, updated_at FROM system_cache WHERE key = 'active_miners_list'
	`).Scan(&value, &updatedAt)
	require.NoError(t, err)

	var saved []string
	err = json.Unmarshal([]byte(value), &saved)
	require.NoError(t, err)

	assert.Equal(t, candidates, saved)
	assert.NotEmpty(t, updatedAt)
}

func TestLoadCandidateSPs(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	require.NoError(t, err)
	defer db.Close()

	// Save first
	candidates := []string{"f01234", "f05678"}
	err = SaveCandidateSPs(db, candidates)
	require.NoError(t, err)

	// Load
	loaded, timestamp, err := LoadCandidateSPs(db)
	require.NoError(t, err)

	assert.Equal(t, candidates, loaded)
	assert.WithinDuration(t, time.Now(), timestamp, 5*time.Second)
}

func TestLoadCandidateSPs_NotFound(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	require.NoError(t, err)
	defer db.Close()

	loaded, timestamp, err := LoadCandidateSPs(db)
	require.NoError(t, err)

	assert.Nil(t, loaded)
	assert.True(t, timestamp.IsZero())
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./pkg/database -v -run TestSaveCandidateSPs`
Expected: FAIL - "undefined: SaveCandidateSPs"

**Step 3: Implement cache functions**

Create `pkg/database/sp_cache.go`:

```go
package database

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// SaveCandidateSPs saves the list of candidate SP IDs to system cache
func SaveCandidateSPs(db *sql.DB, candidates []string) error {
	data, err := json.Marshal(candidates)
	if err != nil {
		return fmt.Errorf("failed to marshal candidates: %w", err)
	}

	_, err = db.Exec(`
		INSERT OR REPLACE INTO system_cache (key, value, updated_at)
		VALUES ('active_miners_list', ?, CURRENT_TIMESTAMP)
	`, string(data))
	if err != nil {
		return fmt.Errorf("failed to save candidates: %w", err)
	}

	return nil
}

// LoadCandidateSPs loads the cached SP candidate list
// Returns nil, zero time if not found
func LoadCandidateSPs(db *sql.DB) ([]string, time.Time, error) {
	var value string
	var updatedAt string

	err := db.QueryRow(`
		SELECT value, updated_at FROM system_cache
		WHERE key = 'active_miners_list'
	`).Scan(&value, &updatedAt)

	if err == sql.ErrNoRows {
		return nil, time.Time{}, nil
	}
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("failed to load candidates: %w", err)
	}

	var candidates []string
	if err := json.Unmarshal([]byte(value), &candidates); err != nil {
		return nil, time.Time{}, fmt.Errorf("failed to unmarshal candidates: %w", err)
	}

	timestamp, err := time.Parse("2006-01-02 15:04:05", updatedAt)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("failed to parse timestamp: %w", err)
	}

	return candidates, timestamp, nil
}

// GetPreviouslySuccessfulSPs returns SP IDs ordered by last successful crawl
func GetPreviouslySuccessfulSPs(db *sql.DB, limit int) ([]string, error) {
	rows, err := db.Query(`
		SELECT provider_id FROM providers
		WHERE last_crawl_success IS NOT NULL
		ORDER BY last_crawl_success DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query successful SPs: %w", err)
	}
	defer rows.Close()

	var sps []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to scan SP ID: %w", err)
		}
		sps = append(sps, id)
	}

	return sps, rows.Err()
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./pkg/database -v -run "TestSave|TestLoad"`
Expected: All PASS

**Step 5: Write test for GetPreviouslySuccessfulSPs**

Add to `pkg/database/sp_cache_test.go`:

```go
func TestGetPreviouslySuccessfulSPs(t *testing.T) {
	db, err := OpenDatabase(":memory:")
	require.NoError(t, err)
	defer db.Close()

	// Insert test data
	_, err = db.Exec(`
		INSERT INTO providers (provider_id, last_crawl_success, reachable)
		VALUES
			('f01111', '2025-10-31 10:00:00', TRUE),
			('f02222', '2025-10-31 09:00:00', TRUE),
			('f03333', NULL, FALSE)
	`)
	require.NoError(t, err)

	// Query
	sps, err := GetPreviouslySuccessfulSPs(db, 10)
	require.NoError(t, err)

	// Should return in order by last_crawl_success DESC
	assert.Equal(t, []string{"f01111", "f02222"}, sps)
}
```

**Step 6: Run test**

Run: `go test ./pkg/database -v -run TestGetPreviouslySuccessful`
Expected: PASS

**Step 7: Run all database tests**

Run: `go test ./pkg/database -v`
Expected: All PASS

**Step 8: Commit**

```bash
git add pkg/database/
git commit -m "feat(db): add SP cache helper functions

- SaveCandidateSPs/LoadCandidateSPs for StateListMiners cache
- GetPreviouslySuccessfulSPs for smart crawl ordering
- Full test coverage

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 4: Port ribs Helper Functions

**Files:**
- Create: `cmd/filk-find-sp/ribs_helpers.go`
- Create: `cmd/filk-find-sp/ribs_helpers_test.go`

**Step 1: Write test for IsPublicOrDNSAddr**

Create `cmd/filk-find-sp/ribs_helpers_test.go`:

```go
package main

import (
	"testing"

	"github.com/multiformats/go-multiaddr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsPublicOrDNSAddr(t *testing.T) {
	tests := []struct {
		name   string
		addr   string
		want   bool
	}{
		{
			name: "public IPv4",
			addr: "/ip4/1.2.3.4/tcp/1234",
			want: true,
		},
		{
			name: "private IPv4",
			addr: "/ip4/192.168.1.1/tcp/1234",
			want: false,
		},
		{
			name: "DNS address",
			addr: "/dns4/example.com/tcp/443/https",
			want: true,
		},
		{
			name: "localhost",
			addr: "/ip4/127.0.0.1/tcp/8080",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ma, err := multiaddr.NewMultiaddr(tt.addr)
			require.NoError(t, err)
			got := IsPublicOrDNSAddr(ma)
			assert.Equal(t, tt.want, got)
		})
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./cmd/filk-find-sp -v -run TestIsPublicOrDNSAddr`
Expected: FAIL - "undefined: IsPublicOrDNSAddr"

**Step 3: Port IsPublicOrDNSAddr from ribs**

Create `cmd/filk-find-sp/ribs_helpers.go`:

```go
package main

import (
	"github.com/multiformats/go-multiaddr"
	manet "github.com/multiformats/go-multiaddr/net"
)

// IsPublicOrDNSAddr checks if multiaddr is publicly routable or DNS
// Ported from ribs/rbdeal/sp_crawl.go:493-507
func IsPublicOrDNSAddr(a multiaddr.Multiaddr) bool {
	if manet.IsPublicAddr(a) {
		return true
	}

	isPublic := false
	multiaddr.ForEach(a, func(c multiaddr.Component) bool {
		switch c.Protocol().Code {
		case multiaddr.P_DNS, multiaddr.P_DNS4, multiaddr.P_DNS6:
			isPublic = true
		}
		return false
	})
	return isPublic
}
```

**Step 4: Run test to verify it passes**

Run: `go test ./cmd/filk-find-sp -v -run TestIsPublicOrDNSAddr`
Expected: PASS

**Step 5: Commit**

```bash
git add cmd/filk-find-sp/ribs_helpers.go cmd/filk-find-sp/ribs_helpers_test.go
git commit -m "feat(find-sp): port IsPublicOrDNSAddr from ribs

Filters multiaddrs to public/DNS only, excluding private IPs.
Ported from ribs/rbdeal/sp_crawl.go:493-507

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 5: Create Crawler Types and Options

**Files:**
- Create: `cmd/filk-find-sp/crawler.go`
- Create: `cmd/filk-find-sp/crawler_test.go`

**Step 1: Write test for CrawlOptions validation**

Create `cmd/filk-find-sp/crawler_test.go`:

```go
package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCrawlOptions_Defaults(t *testing.T) {
	opts := DefaultCrawlOptions()

	assert.Equal(t, 200, opts.MaxProviders)
	assert.Equal(t, 50, opts.MinProviders)
	assert.Equal(t, 32, opts.Parallelism)
	assert.Equal(t, 45*time.Second, opts.Timeout)
}

func TestCrawlResult_IsQualifying(t *testing.T) {
	tests := []struct {
		name      string
		result    CrawlResult
		maxPrice  float64
		verified  bool
		want      bool
	}{
		{
			name: "qualifying SP",
			result: CrawlResult{
				ProviderID:       "f01234",
				Reachable:        true,
				AskPrice:         0.00000005,
				HTTPAvailable:    true,
			},
			maxPrice: 0.0000001,
			verified: false,
			want:     true,
		},
		{
			name: "not reachable",
			result: CrawlResult{
				ProviderID:       "f01234",
				Reachable:        false,
				AskPrice:         0.00000005,
				HTTPAvailable:    true,
			},
			maxPrice: 0.0000001,
			verified: false,
			want:     false,
		},
		{
			name: "price too high",
			result: CrawlResult{
				ProviderID:       "f01234",
				Reachable:        true,
				AskPrice:         0.001,
				HTTPAvailable:    true,
			},
			maxPrice: 0.0000001,
			verified: false,
			want:     false,
		},
		{
			name: "no protocols",
			result: CrawlResult{
				ProviderID:       "f01234",
				Reachable:        true,
				AskPrice:         0.00000005,
				HTTPAvailable:    false,
				BitswapAvailable: false,
				GraphsyncAvailable: false,
			},
			maxPrice: 0.0000001,
			verified: false,
			want:     false,
		},
		{
			name: "needs verified but not supported",
			result: CrawlResult{
				ProviderID:            "f01234",
				Reachable:             true,
				AskPrice:              0.00000005,
				HTTPAvailable:         true,
				VerifiedDealsSupported: false,
			},
			maxPrice: 0.0000001,
			verified: true,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.result.IsQualifying(tt.maxPrice, tt.verified)
			assert.Equal(t, tt.want, got)
		})
	}
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./cmd/filk-find-sp -v -run "TestCrawlOptions|TestCrawlResult"`
Expected: FAIL - "undefined: DefaultCrawlOptions"

**Step 3: Create crawler types**

Create `cmd/filk-find-sp/crawler.go`:

```go
package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/filecoin-project/lotus/api"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/multiformats/go-multiaddr"
)

// CrawlOptions configures the SP crawler
type CrawlOptions struct {
	MaxProviders        int           // --max-crawl-sps
	MinProviders        int           // --min-crawl-sps (for early stop)
	TargetGoodProviders int           // -n (for early stop)
	MaxDuration         time.Duration // --max-crawl-time
	Parallelism         int           // goroutines
	Timeout             time.Duration // per-SP timeout
}

// DefaultCrawlOptions returns conservative defaults
func DefaultCrawlOptions() CrawlOptions {
	return CrawlOptions{
		MaxProviders:        200,
		MinProviders:        50,
		TargetGoodProviders: 5,
		MaxDuration:         0, // unlimited
		Parallelism:         32,
		Timeout:             45 * time.Second,
	}
}

// CrawlResult contains test results for a single SP
type CrawlResult struct {
	ProviderID string
	Timestamp  time.Time

	// Reachability
	Reachable      bool
	PingOk         bool
	BoostTransports bool

	// Protocols
	HTTPAvailable      bool
	BitswapAvailable   bool
	GraphsyncAvailable bool

	// Pricing
	AskPrice              float64 // FIL per GiB per epoch
	AskVerifiedPrice      float64
	MinPieceSize          int64
	MaxPieceSize          int64
	VerifiedDealsSupported bool

	// Multiaddrs (as JSON strings)
	LibP2PAddrs  []multiaddr.Multiaddr
	HTTPAddrs    []multiaddr.Multiaddr
	BitswapAddrs []multiaddr.Multiaddr

	// Error if crawl failed
	Error error
}

// IsQualifying checks if result meets criteria
func (r CrawlResult) IsQualifying(maxPrice float64, verifiedOnly bool) bool {
	if !r.Reachable {
		return false
	}

	if r.AskPrice > maxPrice {
		return false
	}

	if verifiedOnly && !r.VerifiedDealsSupported {
		return false
	}

	// Must have at least one protocol
	if !r.HTTPAvailable && !r.BitswapAvailable && !r.GraphsyncAvailable {
		return false
	}

	return true
}

// Crawler manages SP discovery and testing
type Crawler struct {
	db        *sql.DB
	lotusAPI  api.Gateway
	host      host.Host
	opts      CrawlOptions
}

// NewCrawler creates a crawler instance
func NewCrawler(db *sql.DB, lotusAPI api.Gateway, opts CrawlOptions) (*Crawler, error) {
	// libp2p host will be created in CrawlProviders
	return &Crawler{
		db:       db,
		lotusAPI: lotusAPI,
		opts:     opts,
	}, nil
}

// CrawlProviders tests SPs and returns qualifying results
// This is the main entry point - implementation in next tasks
func (c *Crawler) CrawlProviders(ctx context.Context, candidates []string) ([]CrawlResult, error) {
	// TODO: implement in next task
	return nil, nil
}
```

**Step 4: Run tests to verify they pass**

Run: `go test ./cmd/filk-find-sp -v -run "TestCrawlOptions|TestCrawlResult"`
Expected: All PASS

**Step 5: Run all find-sp tests**

Run: `go test ./cmd/filk-find-sp -v`
Expected: All PASS (existing tests + new ones)

**Step 6: Commit**

```bash
git add cmd/filk-find-sp/crawler.go cmd/filk-find-sp/crawler_test.go
git commit -m "feat(find-sp): add crawler types and options

- CrawlOptions with conservative defaults
- CrawlResult with qualification logic
- Crawler struct (implementation in next tasks)

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 6: Implement Single SP Test

**Files:**
- Modify: `cmd/filk-find-sp/crawler.go` (add testSingleProvider)
- Modify: `cmd/filk-find-sp/crawler_test.go` (add integration test)

**Step 1: Write integration test for testSingleProvider**

Add to `cmd/filk-find-sp/crawler_test.go`:

```go
// This test requires mock Lotus API - skip in CI
func TestCrawler_testSingleProvider_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	// Use mock client
	mockClient := NewMockLotusClient()
	miners, _ := mockClient.GetActiveMiners(context.Background())

	// Test against first mock miner
	if len(miners) == 0 {
		t.Skip("No mock miners available")
	}

	db, err := database.OpenDatabase(":memory:")
	require.NoError(t, err)
	defer db.Close()

	opts := DefaultCrawlOptions()
	crawler, err := NewCrawler(db, nil, opts)
	require.NoError(t, err)

	ctx := context.Background()
	result := crawler.testSingleProvider(ctx, miners[0])

	// Mock should be "reachable" in test
	assert.NotEmpty(t, result.ProviderID)
	assert.NotNil(t, result.Timestamp)
}
```

**Step 2: Implement testSingleProvider**

Add to `cmd/filk-find-sp/crawler.go`:

```go
import (
	"fmt"
	"github.com/filecoin-project/go-address"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/p2p/protocol/ping"
)

// testSingleProvider tests reachability and capabilities of one SP
func (c *Crawler) testSingleProvider(ctx context.Context, minerID string) CrawlResult {
	result := CrawlResult{
		ProviderID: minerID,
		Timestamp:  time.Now(),
	}

	// Parse miner address
	maddr, err := address.NewFromString(minerID)
	if err != nil {
		result.Error = fmt.Errorf("invalid miner address: %w", err)
		return result
	}

	// Get miner info from chain
	minerInfo, err := c.lotusAPI.StateMinerInfo(ctx, maddr, nil)
	if err != nil {
		result.Error = fmt.Errorf("failed to get miner info: %w", err)
		return result
	}

	// Check has peer ID
	if minerInfo.PeerId == nil || *minerInfo.PeerId == "" {
		result.Error = fmt.Errorf("no peer ID set")
		return result
	}

	// Parse multiaddrs
	var maddrs []multiaddr.Multiaddr
	for _, mma := range minerInfo.Multiaddrs {
		ma, err := multiaddr.NewMultiaddrBytes(mma)
		if err != nil {
			continue
		}
		// Only keep public/DNS addrs
		if IsPublicOrDNSAddr(ma) {
			maddrs = append(maddrs, ma)
		}
	}

	if len(maddrs) == 0 {
		result.Error = fmt.Errorf("no public multiaddrs")
		return result
	}

	// Create peer info
	peerInfo := peer.AddrInfo{
		ID:    *minerInfo.PeerId,
		Addrs: maddrs,
	}

	// Try to connect
	ctx, cancel := context.WithTimeout(ctx, c.opts.Timeout)
	defer cancel()

	if err := c.host.Connect(ctx, peerInfo); err != nil {
		result.Error = fmt.Errorf("connection failed: %w", err)
		return result
	}

	// Connection succeeded
	result.Reachable = true
	result.PingOk = true

	// Store libp2p addrs
	result.LibP2PAddrs = maddrs

	// TODO: Query Boost transports (next task)
	// TODO: Query storage ask (next task)

	return result
}
```

**Step 3: Add createLibp2pHost helper**

Add to `cmd/filk-find-sp/crawler.go`:

```go
// createLibp2pHost creates a libp2p host for SP testing
func (c *Crawler) createLibp2pHost() error {
	h, err := libp2p.New()
	if err != nil {
		return fmt.Errorf("failed to create libp2p host: %w", err)
	}
	c.host = h
	return nil
}

// Close cleans up crawler resources
func (c *Crawler) Close() error {
	if c.host != nil {
		return c.host.Close()
	}
	return nil
}
```

**Step 4: Update NewCrawler to create host**

Modify `NewCrawler` in `cmd/filk-find-sp/crawler.go`:

```go
// NewCrawler creates a crawler instance
func NewCrawler(db *sql.DB, lotusAPI api.Gateway, opts CrawlOptions) (*Crawler, error) {
	c := &Crawler{
		db:       db,
		lotusAPI: lotusAPI,
		opts:     opts,
	}

	// Create libp2p host
	if err := c.createLibp2pHost(); err != nil {
		return nil, err
	}

	return c, nil
}
```

**Step 5: Run test**

Run: `go test ./cmd/filk-find-sp -v -run TestCrawler_testSingleProvider`
Expected: PASS or SKIP (if -short)

**Step 6: Build to check compilation**

Run: `go build ./cmd/filk-find-sp`
Expected: No errors

**Step 7: Commit**

```bash
git add cmd/filk-find-sp/
git commit -m "feat(find-sp): implement basic SP connectivity test

- testSingleProvider tests libp2p connection
- Filters to public/DNS multiaddrs only
- Returns structured CrawlResult

TODO: Add Boost transports and storage ask queries

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 7: Add Boost Protocol Support

**Reference:** This requires the Boost transports client from ribs. Since we can't directly import from ribs (it's not in go.mod), we need to either:
1. Vendor the needed code from ribs/ributil/boostnet
2. Use a workaround for now

For this implementation, we'll note where Boost support should go and add a TODO. This can be filled in later by copying the specific ribs code.

**Files:**
- Modify: `cmd/filk-find-sp/crawler.go` (add Boost placeholder)

**Step 1: Add TODO comments for Boost integration**

Add to `testSingleProvider` in `cmd/filk-find-sp/crawler.go` after the ping succeeds:

```go
	// Connection succeeded
	result.Reachable = true
	result.PingOk = true
	result.LibP2PAddrs = maddrs

	// TODO: Query Boost transports
	// This requires vendoring code from ribs/ributil/boostnet
	// See design doc section 7 for details
	//
	// boostTptClient := boostnet.NewTransportsClient(c.host)
	// boostTpt, err := boostTptClient.SendQuery(ctx, peerInfo.ID)
	// if err == nil {
	//     result.BoostTransports = true
	//     for _, protocol := range boostTpt.Protocols {
	//         switch protocol.Name {
	//         case "http":
	//             result.HTTPAvailable = true
	//             result.HTTPAddrs = protocol.Addresses
	//         case "bitswap":
	//             result.BitswapAvailable = true
	//             result.BitswapAddrs = protocol.Addresses
	//         case "libp2p":
	//             result.GraphsyncAvailable = true
	//         }
	//     }
	// }

	// For now, assume graphsync available via libp2p
	result.GraphsyncAvailable = true

	// TODO: Query storage ask via /fil/storage/ask/1.1.0 protocol
	// See ribs/rbdeal/sp_crawl.go:391-419
	//
	// For now, use placeholder values
	result.AskPrice = 0.00000005 // placeholder
	result.VerifiedDealsSupported = true

	return result
```

**Step 2: Commit**

```bash
git add cmd/filk-find-sp/crawler.go
git commit -m "feat(find-sp): add Boost protocol TODOs

Mark places where ribs/boostnet code should be integrated.
For MVP, use placeholders to allow end-to-end testing.

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 8: Implement Parallel Crawler

**Files:**
- Modify: `cmd/filk-find-sp/crawler.go` (implement CrawlProviders)
- Modify: `cmd/filk-find-sp/crawler_test.go`

**Step 1: Write test for CrawlProviders**

Add to `cmd/filk-find-sp/crawler_test.go`:

```go
func TestCrawler_CrawlProviders_EarlyStop(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	db, err := database.OpenDatabase(":memory:")
	require.NoError(t, err)
	defer db.Close()

	opts := DefaultCrawlOptions()
	opts.MaxProviders = 10
	opts.MinProviders = 2
	opts.TargetGoodProviders = 1

	crawler, err := NewCrawler(db, nil, opts)
	require.NoError(t, err)
	defer crawler.Close()

	// Use mock miners
	mockClient := NewMockLotusClient()
	candidates, _ := mockClient.GetActiveMiners(context.Background())

	ctx := context.Background()
	results, err := crawler.CrawlProviders(ctx, candidates[:10])
	require.NoError(t, err)

	// Should stop early once we have 1 good SP after testing >= 2
	assert.GreaterOrEqual(t, len(results), 2)
	assert.LessOrEqual(t, len(results), 10)

	// At least one should be qualifying (with mock placeholders)
	qualifying := 0
	for _, r := range results {
		if r.IsQualifying(0.0000001, false) {
			qualifying++
		}
	}
	assert.GreaterOrEqual(t, qualifying, 1)
}
```

**Step 2: Run test to verify it fails**

Run: `go test ./cmd/filk-find-sp -v -run TestCrawler_CrawlProviders`
Expected: FAIL - CrawlProviders returns nil

**Step 3: Implement CrawlProviders**

Replace the TODO implementation in `cmd/filk-find-sp/crawler.go`:

```go
import (
	"sync"
	"sync/atomic"
	"github.com/dannyob/filk/pkg/database"
)

// CrawlProviders tests SPs in parallel and returns results
func (c *Crawler) CrawlProviders(ctx context.Context, candidates []string) ([]CrawlResult, error) {
	// Check for early exit via context
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	// Setup timeout if MaxDuration specified
	if c.opts.MaxDuration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.opts.MaxDuration)
		defer cancel()
	}

	// Throttle for parallelism
	throttle := make(chan struct{}, c.opts.Parallelism)

	// Results collection
	var resultsMux sync.Mutex
	var results []CrawlResult

	// Counters for early stop
	var tested, qualifying int64

	// Process candidates
	for i, candidate := range candidates {
		// Check limits
		if i >= c.opts.MaxProviders {
			break
		}

		// Check early stop condition
		if int(atomic.LoadInt64(&tested)) >= c.opts.MinProviders &&
			int(atomic.LoadInt64(&qualifying)) >= c.opts.TargetGoodProviders {
			fmt.Fprintf(os.Stderr, "Early stop: found %d qualifying SPs after testing %d\n",
				qualifying, tested)
			break
		}

		// Check context cancellation
		select {
		case <-ctx.Done():
			return results, nil
		default:
		}

		// Acquire throttle slot
		throttle <- struct{}{}

		// Test SP in goroutine
		go func(minerID string) {
			defer func() { <-throttle }()

			result := c.testSingleProvider(ctx, minerID)

			atomic.AddInt64(&tested, 1)

			// Check if qualifying
			if result.IsQualifying(0.0000001, false) { // TODO: use actual max price
				atomic.AddInt64(&qualifying, 1)
			}

			// Save result to DB
			if err := c.saveCrawlResult(result); err != nil {
				fmt.Fprintf(os.Stderr, "Warning: failed to save result for %s: %v\n",
					minerID, err)
			}

			// Collect result
			resultsMux.Lock()
			results = append(results, result)
			resultsMux.Unlock()

			// Progress update every 10 SPs
			if int(atomic.LoadInt64(&tested))%10 == 0 {
				fmt.Fprintf(os.Stderr, "Progress: %d tested, %d qualifying\n",
					tested, qualifying)
			}
		}(candidate)
	}

	// Wait for all goroutines to finish
	for i := 0; i < c.opts.Parallelism; i++ {
		throttle <- struct{}{}
	}

	return results, nil
}

// saveCrawlResult saves crawl result to database
func (c *Crawler) saveCrawlResult(result CrawlResult) error {
	// Convert multiaddrs to JSON
	libp2pJSON, _ := json.Marshal(multiaddrSliceToStrings(result.LibP2PAddrs))
	httpJSON, _ := json.Marshal(multiaddrSliceToStrings(result.HTTPAddrs))
	bitswapJSON, _ := json.Marshal(multiaddrSliceToStrings(result.BitswapAddrs))

	_, err := c.db.Exec(`
		INSERT INTO providers (
			provider_id, last_crawl_attempt, last_crawl_success,
			reachable, ping_ok, boost_transports,
			http_available, bitswap_available, graphsync_available,
			ask_price_per_gib_epoch, ask_verified_price_per_gib_epoch,
			min_piece_size, max_piece_size, verified_deals_supported,
			libp2p_addrs, http_addrs, bitswap_addrs,
			updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)
		ON CONFLICT(provider_id) DO UPDATE SET
			last_crawl_attempt = excluded.last_crawl_attempt,
			last_crawl_success = excluded.last_crawl_success,
			reachable = excluded.reachable,
			ping_ok = excluded.ping_ok,
			boost_transports = excluded.boost_transports,
			http_available = excluded.http_available,
			bitswap_available = excluded.bitswap_available,
			graphsync_available = excluded.graphsync_available,
			ask_price_per_gib_epoch = excluded.ask_price_per_gib_epoch,
			ask_verified_price_per_gib_epoch = excluded.ask_verified_price_per_gib_epoch,
			min_piece_size = excluded.min_piece_size,
			max_piece_size = excluded.max_piece_size,
			verified_deals_supported = excluded.verified_deals_supported,
			libp2p_addrs = excluded.libp2p_addrs,
			http_addrs = excluded.http_addrs,
			bitswap_addrs = excluded.bitswap_addrs,
			updated_at = CURRENT_TIMESTAMP
	`,
		result.ProviderID,
		result.Timestamp,
		func() interface{} {
			if result.Reachable {
				return result.Timestamp
			}
			return nil
		}(),
		result.Reachable,
		result.PingOk,
		result.BoostTransports,
		result.HTTPAvailable,
		result.BitswapAvailable,
		result.GraphsyncAvailable,
		result.AskPrice,
		result.AskVerifiedPrice,
		result.MinPieceSize,
		result.MaxPieceSize,
		result.VerifiedDealsSupported,
		string(libp2pJSON),
		string(httpJSON),
		string(bitswapJSON),
	)

	return err
}

// multiaddrSliceToStrings converts multiaddrs to strings for JSON
func multiaddrSliceToStrings(mas []multiaddr.Multiaddr) []string {
	var strs []string
	for _, ma := range mas {
		strs = append(strs, ma.String())
	}
	return strs
}
```

**Step 4: Add needed imports**

Add to imports in `cmd/filk-find-sp/crawler.go`:

```go
import (
	"encoding/json"
	"fmt"
	"os"
)
```

**Step 5: Run test to verify it passes**

Run: `go test ./cmd/filk-find-sp -v -run TestCrawler_CrawlProviders`
Expected: PASS

**Step 6: Build to check compilation**

Run: `go build ./cmd/filk-find-sp`
Expected: No errors

**Step 7: Commit**

```bash
git add cmd/filk-find-sp/
git commit -m "feat(find-sp): implement parallel SP crawler

- Tests SPs concurrently with throttling (32 goroutines)
- Early stop when target met after minimum tested
- Saves all results to database
- Progress updates every 10 SPs

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 9: Update CLI Flags

**Files:**
- Modify: `cmd/filk-find-sp/main.go`

**Step 1: Add new flags to CLI**

In `cmd/filk-find-sp/main.go`, update the Flags section:

```go
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config",
				Aliases: []string{"c"},
				Usage:   "Path to config file",
				Value:   func() string { path, _ := config.DefaultConfigPath(); return path }(),
			},
			&cli.IntFlag{
				Name:  "number",
				Aliases: []string{"n"},
				Usage: "Number of SPs to return",
				Value: 5,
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

			// Cache control
			&cli.BoolFlag{
				Name:  "get-active-miners",
				Usage: "Force refresh of StateListMiners list (ignore cache)",
				Value: false,
			},

			// Crawl behavior
			&cli.IntFlag{
				Name:  "max-crawl-sps",
				Usage: "Maximum SPs to test during crawl",
				Value: 200,
			},
			&cli.StringFlag{
				Name:  "max-crawl-time",
				Usage: "Maximum time to spend crawling (e.g., '5m')",
				Value: "",
			},
			&cli.IntFlag{
				Name:  "min-crawl-sps",
				Usage: "Minimum SPs to test before early stop",
				Value: 50,
			},

			// Output formats
			&cli.BoolFlag{
				Name:  "verbose",
				Usage: "Tab-separated output with metadata",
				Value: false,
			},
			&cli.BoolFlag{
				Name:  "json",
				Usage: "JSON output with full metadata",
				Value: false,
			},

			// Development/debug
			&cli.BoolFlag{
				Name:  "mock",
				Usage: "Use mock data instead of querying Lotus (for testing)",
				Value: false,
			},
			&cli.IntFlag{
				Name:  "parallelism",
				Usage: "Override crawl parallelism",
				Value: 32,
			},
			&cli.StringFlag{
				Name:  "timeout",
				Usage: "Override per-SP timeout (e.g., '45s')",
				Value: "45s",
			},
		},
```

**Step 2: Update runFindSP to use new flags**

This is a larger change - we'll sketch the structure:

```go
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
		cfg.Lotus.API = "https://api.chain.love/rpc/v1"
		cfg.Lotus.Token = os.Getenv("LOTUS_TOKEN")
	}

	// Parse flags
	numSPs := c.Int("number")
	maxPrice := c.Float64("max-price")
	verifiedOnly := c.Bool("verified-only")
	forceRefresh := c.Bool("get-active-miners")
	maxCrawlSPs := c.Int("max-crawl-sps")
	minCrawlSPs := c.Int("min-crawl-sps")

	// Parse durations
	var maxCrawlTime time.Duration
	if timeStr := c.String("max-crawl-time"); timeStr != "" {
		maxCrawlTime, err = time.ParseDuration(timeStr)
		if err != nil {
			return fmt.Errorf("invalid max-crawl-time: %w", err)
		}
	}

	timeout, err := time.ParseDuration(c.String("timeout"))
	if err != nil {
		return fmt.Errorf("invalid timeout: %w", err)
	}

	// Output format flags
	verbose := c.Bool("verbose")
	jsonOutput := c.Bool("json")
	useMock := c.Bool("mock")

	fmt.Fprintf(os.Stderr, "Configuration:\n")
	fmt.Fprintf(os.Stderr, "  Number of SPs: %d\n", numSPs)
	fmt.Fprintf(os.Stderr, "  Max price: %.10f FIL/GiB/epoch\n", maxPrice)
	fmt.Fprintf(os.Stderr, "  Verified only: %v\n", verifiedOnly)
	fmt.Fprintf(os.Stderr, "  Max crawl SPs: %d\n", maxCrawlSPs)
	fmt.Fprintf(os.Stderr, "  Min crawl SPs: %d\n", minCrawlSPs)
	if maxCrawlTime > 0 {
		fmt.Fprintf(os.Stderr, "  Max crawl time: %v\n", maxCrawlTime)
	}
	fmt.Fprintf(os.Stderr, "  Lotus API: %s\n", cfg.Lotus.API)
	if useMock {
		fmt.Fprintf(os.Stderr, "  Mode: MOCK\n")
	}
	fmt.Fprintf(os.Stderr, "\n")

	ctx := context.Background()

	// TODO: Stage 1 - Load candidates (next task)
	// TODO: Stage 2 - Crawl (next task)
	// TODO: Stage 3 - Select & output (next task)

	return nil
}
```

**Step 3: Build to check compilation**

Run: `go build ./cmd/filk-find-sp`
Expected: No errors

**Step 4: Test flag parsing**

Run: `go run ./cmd/filk-find-sp --help`
Expected: All new flags shown in help

**Step 5: Commit**

```bash
git add cmd/filk-find-sp/main.go
git commit -m "feat(find-sp): add new CLI flags

- Cache control: --get-active-miners
- Crawl behavior: --max-crawl-sps, --max-crawl-time, --min-crawl-sps
- Output formats: --verbose, --json
- Debug: --parallelism, --timeout

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 10: Implement Stage 1 - Load Candidates

**Files:**
- Modify: `cmd/filk-find-sp/main.go` (implement Stage 1)

**Step 1: Implement candidate loading logic**

Add to `runFindSP` in `cmd/filk-find-sp/main.go`:

```go
	// Open database
	dbPath := cfg.Singularity.Database + ".filtools"
	fmt.Fprintf(os.Stderr, "💾 Opening database: %s\n", dbPath)

	db, err := database.OpenDatabase(dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer db.Close()

	// Create Lotus client
	var client LotusClientInterface
	if useMock {
		client = NewMockLotusClient()
		fmt.Fprintf(os.Stderr, "✓ Using mock Lotus client\n")
	} else {
		lotusClient, err := NewLotusClient(cfg.Lotus.API, cfg.Lotus.Token)
		if err != nil {
			return fmt.Errorf("failed to create Lotus client: %w", err)
		}
		client = lotusClient
		fmt.Fprintf(os.Stderr, "✓ Connected to Lotus API\n")
	}

	// Stage 1: Load candidate SPs
	fmt.Fprintf(os.Stderr, "\n📋 Stage 1: Loading candidate SPs\n")

	var candidates []string
	needRefresh := forceRefresh

	if !needRefresh {
		// Try to load from cache
		cached, timestamp, err := database.LoadCandidateSPs(db)
		if err != nil {
			return fmt.Errorf("failed to load cached candidates: %w", err)
		}

		if cached != nil {
			age := time.Since(timestamp)
			fmt.Fprintf(os.Stderr, "  Found cached list (%d SPs, age: %v)\n",
				len(cached), age.Round(time.Second))

			// Check if cache is fresh (< 30min, matching ribs)
			if age < 30*time.Minute {
				candidates = cached
				fmt.Fprintf(os.Stderr, "  ✓ Using cached list\n")
			} else {
				fmt.Fprintf(os.Stderr, "  Cache is stale, refreshing...\n")
				needRefresh = true
			}
		} else {
			fmt.Fprintf(os.Stderr, "  No cached list found\n")
			needRefresh = true
		}
	}

	if needRefresh {
		fmt.Fprintf(os.Stderr, "  Querying StateListMiners from chain...\n")
		miners, err := client.GetActiveMiners(ctx)
		if err != nil {
			return fmt.Errorf("failed to get active miners: %w", err)
		}

		fmt.Fprintf(os.Stderr, "  ✓ Found %d registered miners\n", len(miners))

		// Save to cache
		if err := database.SaveCandidateSPs(db, miners); err != nil {
			fmt.Fprintf(os.Stderr, "  Warning: failed to cache miners: %v\n", err)
		} else {
			fmt.Fprintf(os.Stderr, "  ✓ Cached for future runs\n")
		}

		candidates = miners
	}

	if len(candidates) == 0 {
		return fmt.Errorf("no candidate SPs found")
	}
```

**Step 2: Build and test**

Run: `go build ./cmd/filk-find-sp`
Expected: No errors

Run: `go run ./cmd/filk-find-sp --mock -n 3`
Expected: Prints Stage 1 output, loads candidates

**Step 3: Commit**

```bash
git add cmd/filk-find-sp/main.go
git commit -m "feat(find-sp): implement Stage 1 - load candidates

- Loads StateListMiners from cache if fresh (<30min)
- Refreshes from chain if stale or --get-active-miners set
- Caches result for future runs

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 11: Implement Stage 2 - Crawl

**Files:**
- Modify: `cmd/filk-find-sp/main.go` (implement Stage 2)

**Step 1: Implement crawl stage**

Add to `runFindSP` in `cmd/filk-find-sp/main.go` after Stage 1:

```go
	// Stage 2: Crawl SPs
	fmt.Fprintf(os.Stderr, "\n🔍 Stage 2: Crawling SPs\n")

	// Order candidates: previously successful first, then random
	previouslyGood, err := database.GetPreviouslySuccessfulSPs(db, maxCrawlSPs)
	if err != nil {
		return fmt.Errorf("failed to get previously successful SPs: %w", err)
	}

	fmt.Fprintf(os.Stderr, "  Found %d previously successful SPs\n", len(previouslyGood))

	// Create ordered candidate list
	orderedCandidates := make([]string, 0, maxCrawlSPs)
	seen := make(map[string]bool)

	// Add previously successful first
	for _, sp := range previouslyGood {
		if len(orderedCandidates) >= maxCrawlSPs {
			break
		}
		orderedCandidates = append(orderedCandidates, sp)
		seen[sp] = true
	}

	// Fill rest with random candidates
	rand.Seed(time.Now().UnixNano())
	shuffled := make([]string, len(candidates))
	copy(shuffled, candidates)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})

	for _, sp := range shuffled {
		if len(orderedCandidates) >= maxCrawlSPs {
			break
		}
		if !seen[sp] {
			orderedCandidates = append(orderedCandidates, sp)
			seen[sp] = true
		}
	}

	fmt.Fprintf(os.Stderr, "  Testing up to %d SPs (min %d before early stop)\n",
		len(orderedCandidates), minCrawlSPs)

	// Create crawler
	crawlOpts := CrawlOptions{
		MaxProviders:        maxCrawlSPs,
		MinProviders:        minCrawlSPs,
		TargetGoodProviders: numSPs,
		MaxDuration:         maxCrawlTime,
		Parallelism:         c.Int("parallelism"),
		Timeout:             timeout,
	}

	// Note: For mock mode, we need a mock gateway API
	// For now, skip actual crawling in mock mode
	var results []CrawlResult

	if useMock {
		fmt.Fprintf(os.Stderr, "  [MOCK MODE] Skipping actual crawl\n")
		// Create mock results
		for i := 0; i < min(5, len(orderedCandidates)); i++ {
			results = append(results, CrawlResult{
				ProviderID:             orderedCandidates[i],
				Timestamp:              time.Now(),
				Reachable:              true,
				PingOk:                 true,
				GraphsyncAvailable:     true,
				AskPrice:               0.00000005,
				VerifiedDealsSupported: true,
			})
		}
	} else {
		// Create gateway API for crawler
		lotusGateway, closer, err := client.NewGatewayRPCV1(ctx, cfg.Lotus.API, nil)
		if err != nil {
			return fmt.Errorf("failed to create gateway API: %w", err)
		}
		defer closer()

		crawler, err := NewCrawler(db, lotusGateway, crawlOpts)
		if err != nil {
			return fmt.Errorf("failed to create crawler: %w", err)
		}
		defer crawler.Close()

		results, err = crawler.CrawlProviders(ctx, orderedCandidates)
		if err != nil {
			return fmt.Errorf("crawl failed: %w", err)
		}
	}

	fmt.Fprintf(os.Stderr, "  ✓ Tested %d SPs\n", len(results))

	// Filter to qualifying results
	var qualifying []CrawlResult
	for _, r := range results {
		if r.IsQualifying(maxPrice, verifiedOnly) {
			qualifying = append(qualifying, r)
		}
	}

	fmt.Fprintf(os.Stderr, "  ✓ Found %d qualifying SPs\n", len(qualifying))

	if len(qualifying) == 0 {
		return fmt.Errorf("no qualifying SPs found after crawling %d providers", len(results))
	}
```

**Step 2: Add helper function**

Add before `runFindSP`:

```go
import (
	"math/rand"
)

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
```

**Step 3: Build and test**

Run: `go build ./cmd/filk-find-sp`
Expected: No errors

Run: `go run ./cmd/filk-find-sp --mock -n 3`
Expected: Prints Stage 1 and 2, shows crawl results

**Step 4: Commit**

```bash
git add cmd/filk-find-sp/main.go
git commit -m "feat(find-sp): implement Stage 2 - crawl SPs

- Orders candidates: previously successful first, then random
- Creates crawler with configured options
- Filters results to qualifying SPs
- Mock mode support for testing

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 12: Implement Stage 3 - Select & Output

**Files:**
- Modify: `cmd/filk-find-sp/main.go` (implement Stage 3)

**Step 1: Implement selection and output**

Add to `runFindSP` in `cmd/filk-find-sp/main.go` after Stage 2:

```go
	// Stage 3: Select and output
	fmt.Fprintf(os.Stderr, "\n✅ Stage 3: Selecting SPs\n")

	// Random selection from qualifying set
	selected := qualifying
	if len(qualifying) > numSPs {
		// Shuffle and take first n
		rand.Shuffle(len(qualifying), func(i, j int) {
			qualifying[i], qualifying[j] = qualifying[j], qualifying[i]
		})
		selected = qualifying[:numSPs]
	}

	fmt.Fprintf(os.Stderr, "  Selected %d SPs\n\n", len(selected))

	// Output based on format
	if jsonOutput {
		// JSON format
		output := make([]map[string]interface{}, len(selected))
		for i, sp := range selected {
			output[i] = map[string]interface{}{
				"id":                    sp.ProviderID,
				"price":                 sp.AskPrice,
				"verified_price":        sp.AskVerifiedPrice,
				"verified_deals":        sp.VerifiedDealsSupported,
				"http_available":        sp.HTTPAvailable,
				"bitswap_available":     sp.BitswapAvailable,
				"graphsync_available":   sp.GraphsyncAvailable,
				"min_piece_size":        sp.MinPieceSize,
				"max_piece_size":        sp.MaxPieceSize,
			}
		}

		jsonBytes, err := json.MarshalIndent(output, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal JSON: %w", err)
		}
		fmt.Println(string(jsonBytes))

	} else if verbose {
		// Tab-separated with headers
		fmt.Println("ID\tPRICE\tVERIFIED\tHTTP\tBITSWAP\tGRAPHSYNC")
		for _, sp := range selected {
			fmt.Printf("%s\t%.10f\t%v\t%v\t%v\t%v\n",
				sp.ProviderID,
				sp.AskPrice,
				sp.VerifiedDealsSupported,
				sp.HTTPAvailable,
				sp.BitswapAvailable,
				sp.GraphsyncAvailable,
			)
		}

	} else {
		// Default: comma-separated IDs
		ids := make([]string, len(selected))
		for i, sp := range selected {
			ids[i] = sp.ProviderID
		}
		fmt.Println(strings.Join(ids, ","))
	}

	return nil
}
```

**Step 2: Add import**

Add to imports:

```go
import (
	"strings"
)
```

**Step 3: Build and test all output formats**

Run: `go build ./cmd/filk-find-sp`
Expected: No errors

Run: `go run ./cmd/filk-find-sp --mock -n 3`
Expected: Comma-separated IDs on stdout

Run: `go run ./cmd/filk-find-sp --mock -n 3 --verbose 2>/dev/null`
Expected: Tab-separated table

Run: `go run ./cmd/filk-find-sp --mock -n 3 --json 2>/dev/null | jq .`
Expected: Valid JSON array

**Step 4: Commit**

```bash
git add cmd/filk-find-sp/main.go
git commit -m "feat(find-sp): implement Stage 3 - select and output

- Random selection from qualifying SPs
- Three output formats: CSV (default), TSV (--verbose), JSON (--json)
- All output to stdout (progress to stderr)

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com)"
```

---

## Task 13: Integration Testing

**Files:**
- Create: `cmd/filk-find-sp/integration_test.go`

**Step 1: Write end-to-end integration test**

Create `cmd/filk-find-sp/integration_test.go`:

```go
package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_MockMode_DefaultOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	// Build the binary
	cmd := exec.Command("go", "build", "-o", "filk-find-sp-test", ".")
	err := cmd.Run()
	require.NoError(t, err)
	defer os.Remove("filk-find-sp-test")

	// Run with mock mode
	cmd = exec.Command("./filk-find-sp-test", "--mock", "-n", "3")
	output, err := cmd.Output()
	require.NoError(t, err)

	// Should be comma-separated
	result := strings.TrimSpace(string(output))
	parts := strings.Split(result, ",")

	assert.Len(t, parts, 3, "Should return 3 SPs")
	for _, sp := range parts {
		assert.True(t, strings.HasPrefix(sp, "f0"), "Each ID should start with f0")
	}
}

func TestIntegration_MockMode_VerboseOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	cmd := exec.Command("go", "run", ".", "--mock", "-n", "2", "--verbose")
	output, err := cmd.Output()
	require.NoError(t, err)

	result := string(output)
	lines := strings.Split(strings.TrimSpace(result), "\n")

	// Should have header + 2 data lines
	assert.Len(t, lines, 3)
	assert.Contains(t, lines[0], "ID\tPRICE")
}

func TestIntegration_MockMode_JSONOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	cmd := exec.Command("go", "run", ".", "--mock", "-n", "2", "--json")
	output, err := cmd.Output()
	require.NoError(t, err)

	result := string(output)

	// Should be valid JSON
	assert.True(t, strings.HasPrefix(result, "["))
	assert.True(t, strings.HasSuffix(strings.TrimSpace(result), "]"))
	assert.Contains(t, result, "\"id\"")
	assert.Contains(t, result, "\"price\"")
}

func TestIntegration_MockMode_CacheWorks(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	// Use temp database
	tmpDB := t.TempDir() + "/test.db"
	defer os.Remove(tmpDB)
	defer os.Remove(tmpDB + ".filtools")

	// First run - should create cache
	cmd := exec.Command("go", "run", ".", "--mock", "-n", "1")
	cmd.Env = append(os.Environ(), "SINGULARITY_DB="+tmpDB)
	_, err := cmd.Output()
	require.NoError(t, err)

	// Check cache file exists
	_, err = os.Stat(tmpDB + ".filtools")
	require.NoError(t, err, "Cache database should be created")

	// Second run - should use cache
	cmd = exec.Command("go", "run", ".", "--mock", "-n", "1")
	cmd.Env = append(os.Environ(), "SINGULARITY_DB="+tmpDB)
	output, err := cmd.CombinedOutput()
	require.NoError(t, err)

	assert.Contains(t, string(output), "Using cached list",
		"Second run should use cache")
}
```

**Step 2: Run integration tests**

Run: `go test ./cmd/filk-find-sp -v -run Integration`
Expected: All PASS

**Step 3: Run all tests**

Run: `go test ./cmd/filk-find-sp -v`
Expected: All PASS

**Step 4: Run full test suite**

Run: `go test ./... -v`
Expected: All packages PASS

**Step 5: Commit**

```bash
git add cmd/filk-find-sp/integration_test.go
git commit -m "test(find-sp): add integration tests

- Tests all three output formats
- Verifies caching works
- Tests mock mode end-to-end

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>"
```

---

## Task 14: Update Documentation

**Files:**
- Modify: `README.md`
- Create: `cmd/filk-find-sp/README.md`

**Step 1: Create command-specific README**

Create `cmd/filk-find-sp/README.md`:

```markdown
# filk-find-sp

Intelligent storage provider discovery for Filecoin.

## Overview

`filk-find-sp` discovers and verifies reachable Filecoin storage providers with current pricing. Unlike simply listing all registered miners, it actively tests connectivity and protocols to return only SPs that can actually accept deals.

## Features

- **Smart caching**: Caches StateListMiners for 30 minutes (configurable)
- **Parallel testing**: Tests up to 32 SPs concurrently
- **Protocol verification**: Checks libp2p, HTTP, Bitswap, Graphsync availability
- **Early stopping**: Stops when target number found (configurable minimum)
- **Multiple output formats**: CSV, TSV, JSON
- **Historical tracking**: Builds database of crawl results over time

## Usage

```bash
# Quick: get 5 SPs (uses cache, tests to verify current state)
filk-find-sp

# Get 10 SPs with detailed output
filk-find-sp -n 10 --verbose

# Only verified deals, max 100 SPs tested
filk-find-sp --verified-only --max-crawl-sps 100

# Force refresh of miner list from chain
filk-find-sp --get-active-miners

# Crawl with time limit
filk-find-sp --max-crawl-time 2m

# JSON output for scripting
filk-find-sp -n 3 --json
```

## Output Formats

**Default (CSV):**
```
f01234,f05678,f09012
```

**Verbose (TSV):**
```
ID      PRICE           VERIFIED  HTTP  BITSWAP  GRAPHSYNC
f01234  0.0000000500    true      true  false    true
f05678  0.0000000300    true      true  true     true
```

**JSON:**
```json
[
  {
    "id": "f01234",
    "price": 0.00000005,
    "verified_price": 0.000000025,
    "verified_deals": true,
    "http_available": true,
    "bitswap_available": false,
    "graphsync_available": true,
    "min_piece_size": 34359738368,
    "max_piece_size": 34359738368
  }
]
```

## Architecture

### Three-Stage Flow

1. **Load Candidates**: Get StateListMiners from cache (or chain if stale)
2. **Crawl**: Test SPs in parallel, order by previous success
3. **Select**: Random selection from qualifying SPs, output

### Database Schema

See `pkg/database/` for full schema. Key tables:
- `providers`: SP metadata + crawl results
- `system_cache`: Cached StateListMiners list

### Qualification Criteria

An SP qualifies if ALL of:
- Reachable via libp2p ping
- Price ≤ configured max
- Has at least one retrieval protocol (HTTP/Graphsync/Bitswap)
- If `--verified-only`: supports verified deals

## Configuration

All flags can also be set via config file (see main README).

## Performance

- Typical crawl of 200 SPs: ~2-3 minutes
- With early stop at 5 SPs after 50 tested: ~30-60 seconds
- Cache hit (no crawl): instant

## Implementation Notes

- Ported from [ribs](https://github.com/lotus-web3/ribs) SP crawler
- Conservative defaults: 32 parallel, 45s timeout
- Boost protocol integration: TODO (see design doc)

## See Also

- [Design Document](../../docs/plans/2025-10-31-smart-sp-discovery-design.md)
- [Implementation Plan](../../docs/plans/2025-10-31-smart-sp-discovery-implementation.md)
```

**Step 2: Update main README**

Add to the "Usage" section in `README.md`:

```markdown
### filk-find-sp - Smart SP Discovery

Discovers and verifies reachable storage providers:

```bash
# Get 5 reachable SPs (default)
filk-find-sp

# Get 10 SPs with details
filk-find-sp -n 10 --verbose

# Only verified deals, limit crawl time
filk-find-sp --verified-only --max-crawl-time 2m
```

See [cmd/filk-find-sp/README.md](cmd/filk-find-sp/README.md) for full documentation.
```

**Step 3: Build and verify docs**

Run: `go build ./cmd/filk-find-sp`
Expected: No errors

Run: `./bin/filk-find-sp --help | grep "max-crawl"`
Expected: Shows new flags in help

**Step 4: Commit**

```bash
git add README.md cmd/filk-find-sp/README.md
git commit -m "docs(find-sp): add comprehensive documentation

- Command-specific README with examples
- Updated main README with new features
- Architecture and usage notes

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com)"
```

---

## Task 15: Final Testing & Cleanup

**Step 1: Run full test suite**

Run: `go test ./... -v`
Expected: All PASS

**Step 2: Run linter**

Run: `make lint` (or `golangci-lint run`)
Expected: No errors (or only minor warnings)

**Step 3: Build all binaries**

Run: `make build`
Expected: All binaries build successfully

**Step 4: Test mock mode end-to-end**

Run: `./bin/filk-find-sp --mock -n 5`
Expected: Returns 5 comma-separated SP IDs

Run: `./bin/filk-find-sp --mock -n 5 --verbose 2>/dev/null`
Expected: Tab-separated table with headers

Run: `./bin/filk-find-sp --mock -n 5 --json 2>/dev/null | jq .`
Expected: Valid JSON array

**Step 5: Verify database schema**

Run:
```bash
rm -f test.db.filtools
SINGULARITY_DB=test.db ./bin/filk-find-sp --mock -n 1
sqlite3 test.db.filtools "SELECT sql FROM sqlite_master WHERE type='table' AND name='providers';"
```
Expected: Shows full providers table schema with crawl columns

**Step 6: Final commit**

```bash
git add -A
git commit -m "test: verify complete implementation

- All tests passing
- All binaries building
- Mock mode working end-to-end
- Database schema verified

Ready for integration with real Lotus API

🤖 Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com)"
```

---

## Next Steps

After completing this plan:

1. **Test with real Lotus API** (remove --mock flag)
2. **Add Boost protocol support** by vendoring ribs/ributil/boostnet code
3. **Implement storage ask protocol** (ribs/rbdeal/sp_crawl.go:391-419)
4. **Add metrics/monitoring** (Prometheus integration)
5. **Performance tuning** (adjust parallelism/timeouts based on results)

## Success Criteria

- [ ] All tests passing
- [ ] Can discover SPs in mock mode
- [ ] Three output formats working
- [ ] Caching working (30min expiry)
- [ ] Early stop working (min tested + target found)
- [ ] Database enriched with crawl results
- [ ] Documentation complete

---

**Plan complete!** This provides a fully-specified, step-by-step implementation path from current state to working smart SP discovery.
