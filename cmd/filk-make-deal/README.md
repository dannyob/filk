# filk-make-deal

Create storage deals with Filecoin providers using the sp_pool architecture.

## Overview

`filk-make-deal` creates storage deals by proposing CAR files to storage providers. It integrates with the sp_pool system for provider lifecycle management and threshold-based failure handling.

## Features

- **Three Input Modes**: stdin pipe, explicit --provider flag, or automatic sp_pool query
- **Smart SP Selection**: Active providers prioritized over candidates
- **Threshold-Based Failure Handling**: 3 failures with 0 successes = permanently failed
- **Audit Trail**: Complete deal attempt history in deals table
- **Status Tracking**: Automatic SP status updates during deal flow

## Installation

```bash
go install github.com/dannyob/filk/cmd/filk-make-deal@latest
```

Or from source:

```bash
cd filk
go build ./cmd/filk-make-deal
```

## Usage

### Basic Usage

```bash
# Query sp_pool automatically
filk-make-deal mydata.car

# Specify providers explicitly
filk-make-deal --provider f01234,f05678 mydata.car

# Pipe from filk-find-sp
filk-find-sp -n 5 | filk-make-deal mydata.car

# Mock mode (no actual proposals)
filk-make-deal --mock --provider f01234 mydata.car
```

### Command-Line Options

```
--count, -n NUM        Number of deals to create (default: 3)
--duration DURATION    Deal duration, e.g., "180d" or "518400" epochs (default: 180d)
--verified             Create verified deals (Fil+ datacap)
--provider IDs         Comma-separated provider IDs (e.g., f01234,f05678)
--mock                 Use mock mode (no actual deal proposals)
--config PATH          Path to config file
```

### Duration Format

Durations can be specified as:
- **Days**: `180d` (converted to 518400 epochs, 1 day = 2880 epochs)
- **Epochs**: `518400` (direct epoch count)

## Input Modes

`filk-make-deal` supports three input modes in priority order:

### 1. Stdin Pipe (Highest Priority)

When stdin is piped (not a terminal), providers are read as comma-separated IDs:

```bash
# Single line
echo "f01234,f05678,f09012" | filk-make-deal mydata.car

# From filk-find-sp
filk-find-sp -n 5 | filk-make-deal mydata.car

# From file
cat providers.txt | filk-make-deal mydata.car
```

**Format**: Comma-separated provider IDs, whitespace is trimmed.

### 2. Explicit --provider Flag

Override sp_pool query with specific providers:

```bash
filk-make-deal --provider f01234,f05678 mydata.car
```

Useful for:
- Testing specific providers
- Retrying failed providers
- Manual provider selection

### 3. Automatic sp_pool Query (Default)

When no stdin or explicit providers, queries sp_pool automatically:

```bash
filk-make-deal mydata.car
```

**Behavior**:
- Queries for `active` and `candidate` SPs
- Active SPs prioritized (have successful deal history)
- Excludes `deal_failed` SPs (≥3 failures with 0 successes)
- Returns up to `--count` providers (default 3)

## SP Status Lifecycle

Storage providers transition through statuses during deal creation:

```
candidate/active → in_use → (success) → active
                          → (failure) → candidate/deal_failed
```

### Status Transitions

1. **Before Deal Attempt**: `MarkSPInUse()`
   - `candidate` → `in_use`
   - `active` → `in_use`

2. **On Deal Success**: `MarkSPDealSuccess()`
   - `in_use` → `active`
   - Increments `deal_successes` counter
   - Records timestamp in `last_deal_timestamp`

3. **On Deal Failure**: `MarkSPDealFailure()`
   - Increments `deal_attempts` counter
   - Records error in `last_deal_error`
   - Status logic:
     - If `deal_attempts >= 3 AND deal_successes == 0`: `in_use` → `deal_failed`
     - Else if `deal_successes > 0`: `in_use` → `active`
     - Else: `in_use` → `candidate`

### Threshold-Based Failure Handling

The **3-strike threshold** prevents wasting resources on permanently failed SPs:

- **Before any successes**: 3 failures → `deal_failed` status
- **After at least one success**: Failures don't trigger permanent failure
- **`deal_failed` SPs**: Excluded from all queries, never retried

**Example scenarios**:

```
Candidate SP, 3 failures, 0 successes → deal_failed (permanently excluded)
Active SP, 5 failures, 2 successes → active (continues to be used)
Candidate SP, 2 failures, 0 successes → candidate (still available)
```

## Database Schema

### sp_pool Table

Working set of storage providers with lifecycle tracking:

```sql
CREATE TABLE sp_pool (
    provider_id TEXT PRIMARY KEY,
    status TEXT NOT NULL CHECK(status IN ('candidate', 'in_use', 'active', 'deal_failed')),
    last_crawl_price REAL,
    last_crawl_protocols TEXT,
    last_crawl_timestamp TIMESTAMP,
    deal_attempts INTEGER DEFAULT 0,
    deal_successes INTEGER DEFAULT 0,
    last_deal_timestamp TIMESTAMP,
    last_deal_error TEXT,
    added_at TIMESTAMP NOT NULL
);
```

**Fields**:
- `status`: Current lifecycle state
- `deal_attempts`: Total deal attempts (successes + failures)
- `deal_successes`: Successful deal count
- `last_deal_timestamp`: Most recent deal attempt time
- `last_deal_error`: Most recent error message (if any)

### deals Table

Audit trail of all deal attempts:

```sql
CREATE TABLE deals (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    provider_id TEXT NOT NULL,
    car_file TEXT NOT NULL,
    piece_cid TEXT NOT NULL,
    attempted_at TIMESTAMP NOT NULL,
    success BOOLEAN NOT NULL,
    error_message TEXT,
    FOREIGN KEY (provider_id) REFERENCES sp_pool(provider_id)
);
```

**Purpose**: Complete history of every deal attempt for debugging and analytics.

## Example Workflows

### Standard Workflow (sp_pool integration)

```bash
# 1. Create CAR file
filk-make-car -o mydata.car /path/to/data/

# 2. Ensure sp_pool has candidates (filk-find-sp refills automatically)
filk-find-sp -n 10

# 3. Create deals (queries sp_pool automatically)
filk-make-deal --count 5 mydata.car
```

### Piped Workflow (Unix-style composition)

```bash
# Find and propose in one command
filk-find-sp -n 5 | filk-make-deal mydata.car

# With filtering
filk-find-sp -n 20 --max-price 0.0000001 | filk-make-deal --count 3 mydata.car
```

### Manual Provider Selection

```bash
# Test specific providers
filk-make-deal --mock --provider f01234,f05678 mydata.car

# Retry failed provider (debugging)
filk-make-deal --provider f01234 --verified mydata.car
```

### Verified Deals (Fil+)

```bash
filk-make-deal --verified --count 5 mydata.car
```

## Monitoring Deal Status

Query the database to monitor deal progress:

```bash
# View sp_pool status
sqlite3 singularity.db.filtools <<EOF
SELECT provider_id, status, deal_attempts, deal_successes, last_deal_error
FROM sp_pool
ORDER BY status, deal_successes DESC;
EOF

# View recent deal attempts
sqlite3 singularity.db.filtools <<EOF
SELECT provider_id, car_file, success, attempted_at, error_message
FROM deals
ORDER BY attempted_at DESC
LIMIT 10;
EOF

# Find failed SPs
sqlite3 singularity.db.filtools <<EOF
SELECT provider_id, deal_attempts, last_deal_error
FROM sp_pool
WHERE status = 'deal_failed';
EOF
```

## Mock Mode

Use `--mock` for testing without making actual deal proposals:

```bash
filk-make-deal --mock --provider f01234 mydata.car
```

**Mock mode**:
- Simulates deal proposal flow
- Updates database status normally
- Logs deals to audit trail
- Useful for testing workflows and database updates

## Configuration

Database location can be configured via:

1. **Environment variable**:
   ```bash
   export SINGULARITY_DB="/path/to/database.db"
   ```

2. **Config file** (`~/.filk/config.toml`):
   ```toml
   [singularity]
   database = "/path/to/database.db"
   api_url = "http://localhost:9090"
   ```

3. **Command-line flag**:
   ```bash
   filk-make-deal --config /path/to/config.toml mydata.car
   ```

**FilTools database**: `{SINGULARITY_DB}.filtools` (appended to Singularity database path)

## Error Handling

Common errors and solutions:

**"no providers available"**
- sp_pool is empty or all SPs are `deal_failed`
- Solution: Run `filk-find-sp` to refill the pool

**"CAR file not found"**
- CAR file path is incorrect
- Solution: Verify path or create CAR with `filk-make-car`

**"failed to open database"**
- Database path is incorrect or inaccessible
- Solution: Check config and file permissions

**Deal failures**
- Check `last_deal_error` in sp_pool table
- Verify provider is reachable with `filk-find-sp --mock`

## See Also

- **filk-find-sp**: Discover and manage storage provider pool
- **filk-make-car**: Create CAR files from directories
- **Singularity**: Large-scale Filecoin onboarding platform
