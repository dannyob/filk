# Smart Storage Provider Discovery - Design Document

**Date:** 2025-10-31
**Component:** filk-find-sp
**Status:** Approved for Implementation

## Overview

This design transforms `filk-find-sp` from a simple SP lister into an intelligent crawler that tests real-time reachability, caches results, and returns verified SPs ready for deal-making.

**Key principle:** Always crawl to verify current state, but use cached history to optimize which SPs to test first.

## Goals

1. Find truly reachable SPs (not just registered ones)
2. Verify current pricing and capabilities
3. Return only SPs that can actually accept deals right now
4. Build historical database for smart candidate selection
5. Support fast turnaround (early stopping when enough SPs found)

## Architecture

### Three-Stage Flow

**Stage 1: Load Candidate SPs**
- Check `system_cache` table for StateListMiners result
- If missing or >30min old (or `--get-active-miners` flag): query StateListMiners from Lotus chain
- Cache result (~3000 SP IDs)
- This gives us the master list of all registered SPs

**Stage 2: Select Crawl Candidates & Crawl**
- Order candidates: Previously successful SPs first (by `last_crawl_success DESC`), then random
- Crawl up to `--max-crawl-sps` (default 200) or until `--max-crawl-time` reached
- Test each SP in parallel (32 goroutines, 45s timeout per SP):
  - libp2p connectivity test
  - Boost transports protocol query
  - Storage ask query for current pricing
  - Protocol validation (HTTP/Bitswap/Graphsync availability)
- Filter in real-time to qualifying SPs (reachable + price OK + protocols available)
- Early stop: If found ≥ `-n` qualifying SPs AND tested ≥ `--min-crawl-sps` (default 50), stop
- Save ALL crawl results to database (success and failure)

**Stage 3: Select & Output**
- From qualifying SPs found during crawl, randomly select `-n` SPs (default 5)
- If insufficient SPs found, return what we have with warning
- Output formats:
  - Default: comma-separated IDs (`f01234,f05678,f09012`)
  - `--verbose`: tab-separated with metadata, one per line
  - `--json`: full JSON with metadata

### Qualifying SP Criteria

An SP qualifies if it meets ALL of:
- `reachable = true` (libp2p ping succeeded in this crawl)
- `ask_price_per_gib_epoch <= maxPrice` (from config or `--max-price` flag)
- Has at least one retrieval protocol available: HTTP OR Graphsync OR Bitswap
- If `--verified-only` flag set: `verified_deals_supported = true`

## Database Schema

### Two-Tier Approach

**providers table** (enriched with crawl data):

```sql
CREATE TABLE providers (
    -- Basic identity
    provider_id TEXT PRIMARY KEY,

    -- Chain data cache
    discovered_at TIMESTAMP,
    last_chain_check TIMESTAMP,
    has_peer_id BOOLEAN,
    raw_power_bytes INTEGER,

    -- Crawl results (from testing)
    last_crawl_attempt TIMESTAMP,
    last_crawl_success TIMESTAMP,
    reachable BOOLEAN,
    ping_ok BOOLEAN,
    boost_transports BOOLEAN,
    http_available BOOLEAN,
    bitswap_available BOOLEAN,
    graphsync_available BOOLEAN,

    -- Pricing & capabilities
    ask_price_per_gib_epoch REAL,
    ask_verified_price_per_gib_epoch REAL,
    min_piece_size INTEGER,
    max_piece_size INTEGER,
    verified_deals_supported BOOLEAN,

    -- Multiaddrs (JSON)
    libp2p_addrs TEXT,
    http_addrs TEXT,
    bitswap_addrs TEXT
);

CREATE INDEX idx_reachable_price ON providers(reachable, ask_price_per_gib_epoch)
    WHERE reachable = TRUE;
CREATE INDEX idx_last_crawl_success ON providers(last_crawl_success DESC);
```

**system_cache table** (for StateListMiners cache):

```sql
CREATE TABLE system_cache (
    key TEXT PRIMARY KEY,
    value TEXT,              -- JSON blob
    updated_at TIMESTAMP
);
```

The `active_miners_list` key stores the full StateListMiners result, checked for 30min freshness (matching ribs default).

## Crawling Logic

Ported from ribs (`rbdeal/sp_crawl.go`) with adaptations.

### Crawler Configuration

```go
type CrawlOptions struct {
    MaxProviders        int           // --max-crawl-sps (default 200)
    MaxDuration         time.Duration // --max-crawl-time (default unlimited)
    MinProviders        int           // --min-crawl-sps (default 50)
    TargetGoodProviders int           // -n (for early stopping)
    Parallelism         int           // default 32 (conservative from ribs' 64)
    Timeout             time.Duration // default 45s per SP
}
```

### Per-SP Test Process

1. Parse miner address → `address.Address`
2. Call `StateMinerInfo(ctx, addr)` to get peer ID + multiaddrs
3. Filter to public multiaddrs only (skip private IPs)
4. **Ping test:** `host.Connect(ctx, peerInfo)` with 45s timeout
   - If fails → mark unreachable, save, continue
   - If succeeds → set `ping_ok=true, reachable=true`
5. **Boost transports query:** `boostnet.NewTransportsClient(host).SendQuery(ctx, peerID)`
   - Parse protocols: HTTP, Bitswap, libp2p
   - For HTTP: test `/info` endpoint
   - For Bitswap: attempt ping on bitswap addrs
6. **Storage ask query:** Open stream on `/fil/storage/ask/1.1.0`
   - Send AskRequest, parse AskResponse
   - Calculate normalized prices (attoFIL/byte/epoch → FIL/GiB/epoch)
7. **Save to database:** Update all provider fields

### Concurrency & Throttling

- 32 parallel goroutines (conservative, compared to ribs' 64)
- Channel-based throttling (buffered channel size = parallelism)
- 45s timeout per SP (longer than ribs' 30s for reliability)
- Progress updates every 10 SPs tested

### Early Stop Logic

```go
if qualifyingProviders >= opts.TargetGoodProviders &&
   testedCount >= opts.MinProviders {
    stopCrawling()
}
```

## Command-Line Interface

### Core Command
```bash
filk-find-sp [flags]
```

### Flags

**Essential:**
```
-n, --number INT              Number of SPs to return (default: 5, optional)
-c, --config PATH             Path to config file
    --max-price FLOAT         Max price per GiB/epoch (default: 0.0000001 FIL)
    --verified-only           Only return SPs supporting verified deals
```

**Crawl behavior:**
```
    --get-active-miners       Force refresh of StateListMiners (ignore 30min cache)
    --max-crawl-sps INT       Max SPs to test during crawl (default: 200)
    --max-crawl-time DURATION Max time to spend crawling (e.g., "5m")
    --min-crawl-sps INT       Min SPs to test before early stop (default: 50)
```

**Output formats:**
```
    --verbose                 Tab-separated with metadata, one per line
    --json                    JSON array with full metadata
    (default: comma-separated SP IDs)
```

**Development/debug:**
```
    --mock                    Use mock data (keep existing for testing)
    --parallelism INT         Override crawl parallelism (default: 32)
    --timeout DURATION        Override per-SP timeout (default: 45s)
```

### Usage Examples

```bash
# Quick: get 5 SPs (uses cache for candidates, crawls to verify)
filk-find-sp

# Get 10 SPs with detailed output
filk-find-sp -n 10 --verbose

# Crawl with time limit, output JSON
filk-find-sp -n 3 --max-crawl-time 2m --json

# Force fresh candidate list from chain
filk-find-sp --get-active-miners

# Only verified deals, max 100 SPs tested
filk-find-sp --verified-only --max-crawl-sps 100
```

## Error Handling

### Insufficient Results
- If `foundSPs < n` after crawling: output warning to stderr, return what we found
- Exit code: 0 (not fatal, user can retry with different params)

### Network Failures
- Per-SP failures: expected, logged but not fatal
- StateListMiners fails: exit code 1
- >90% crawl attempts fail: warn about network issues
- ALL crawls fail: exit code 1 with helpful message

### Database Issues
- Missing database: create with schema
- Database locked: retry with exponential backoff (up to 5s)
- Write fails: log warning, continue (crawl data is advisory)

### Timeouts
- Per-SP: 45s (configurable via `--timeout`)
- Max crawl time: unlimited default, respects `--max-crawl-time`
- On timeout: stop crawling, return results found so far

### Progress Output
All progress to stderr (stdout reserved for SP list):
```
Loading candidate SPs from cache...
Crawling SPs: 10/200 tested, 3 qualifying...
Found 5 qualifying SPs, stopping early
```

## Code Organization

### File Structure
```
cmd/filk-find-sp/
├── main.go           # CLI setup, flags, main flow
├── lotus.go          # Lotus API client (existing, update StateListMiners caching)
├── crawler.go        # NEW: SP crawling logic (port from ribs)
├── database.go       # NEW: Database ops for providers table
├── selection.go      # NEW: Candidate selection and filtering
└── lotus_test.go     # Existing tests
```

### New Dependencies
```go
import (
    "github.com/libp2p/go-libp2p"
    "github.com/libp2p/go-libp2p/core/host"
    "github.com/libp2p/go-libp2p/core/peer"
    "github.com/libp2p/go-libp2p/p2p/protocol/ping"
    "github.com/lotus-web3/ribs/ributil/boostnet"
    "github.com/filecoin-project/go-fil-markets/storagemarket/network"
    "github.com/multiformats/go-multiaddr"
    manet "github.com/multiformats/go-multiaddr/net"
)
```

### Key Functions

**crawler.go:**
- `CrawlProviders(ctx, db, candidates, opts) ([]Provider, error)` - main crawl orchestrator
- `testSingleProvider(ctx, host, lotusAPI, minerAddr) (*CrawlResult, error)` - per-SP test
- `createLibp2pHost() (host.Host, error)` - shared libp2p host for all tests
- `queryBoostTransports(ctx, host, peerID) (*TransportInfo, error)` - Boost protocol query
- `queryStorageAsk(ctx, host, peerID, minerAddr) (*StorageAsk, error)` - ask protocol query

**database.go:**
- `InitDatabase(path string) (*DB, error)` - create/migrate schema
- `LoadCandidateSPs(db) ([]string, error)` - load from system_cache
- `SaveCandidateSPs(db, sps, timestamp)` - save StateListMiners result
- `GetPreviouslySuccessful(db, limit) ([]string, error)` - ordered by last_crawl_success DESC
- `SaveCrawlResult(db, result) error` - update provider row with test results

**selection.go:**
- `SelectCrawlCandidates(db, maxCount) ([]string, error)` - smart-ordered candidate list
- `FilterQualifyingSPs(results, criteria) ([]Provider, error)` - apply qualification filters
- `RandomSelect(sps, n) ([]Provider, error)` - random selection from qualifying set

### Code to Port from ribs

From `ribs/rbdeal/sp_crawl.go`:
- Lines 442-467: `GetAddrInfo()` function
- Lines 469-491: `doRpc()` function for ask protocol
- Lines 493-507: `IsPublicOrDNSAddr()` function
- Lines 204-422: Main goroutine crawl loop (adapt to our structure)

## Implementation Notes

1. **Database migration:** If existing `providers` table exists with old schema, need migration logic
2. **Progress tracking:** Use atomic counters for thread-safe progress updates
3. **Context cancellation:** Respect context cancellation for graceful shutdown
4. **Logging:** Use structured logging (existing log setup) for crawl events
5. **Testing:** Mock Lotus API and libp2p for unit tests, keep `--mock` flag functional

## Future Enhancements

- Adaptive parallelism based on success rate
- SP reputation scoring (currently just random selection)
- Prometheus metrics for crawl statistics
- gRPC API for programmatic access
- Background crawler daemon (continuous updating)
