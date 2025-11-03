# filk

[![Tests](https://github.com/dannyob/filk/actions/workflows/test.yml/badge.svg)](https://github.com/dannyob/filk/actions/workflows/test.yml)
[![Build](https://github.com/dannyob/filk/actions/workflows/build.yml/badge.svg)](https://github.com/dannyob/filk/actions/workflows/build.yml)
[![Coverage](https://github.com/dannyob/filk/actions/workflows/coverage.yml/badge.svg)](https://github.com/dannyob/filk/actions/workflows/coverage.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/dannyob/filk)](https://goreportcard.com/report/github.com/dannyob/filk)

Unix-style command-line tools for Filecoin onboarding.

## Overview

**filk** is a (currently vibe-coded) collection of simple, composable command-line tools for working with Filecoin storage. Each tool does one thing well and can be combined with standard Unix tools.

The tools share state through a **SQLite database** that tracks:
- Storage provider metadata and reputation scores
- CAR file details and piece CIDs
- Deal proposals and their status

### Tools

- **filk-make-car** - Create CAR files from directories with proper UnixFS structure
- **filk-find-sp** - Discover and evaluate Filecoin storage providers
- **filk-make-deal** - Create storage deals with providers

## Installation

### Using Go Install

```bash
go install github.com/dannyob/filk/cmd/...@latest
```

### Building from Source

```bash
git clone https://github.com/dannyob/filk
cd filk
make build
make install  # Optional: installs to $GOPATH/bin
```

## Prerequisites

- **Go 1.25.3 or later**
- **Singularity daemon** (for some operations) - [Installation guide](https://github.com/data-preservation-programs/singularity)
- **Lotus API access** (for storage provider discovery) - defaults to public mainnet endpoint

## Quick Start

### Create a CAR file from a directory

```bash
filk-make-car -o mydata.car /path/to/data/
```

This creates a CAR (Content Addressable aRchive) file with proper UnixFS directory structure.

### Find storage providers

```bash
# Get 5 SPs (refills pool if needed)
filk-find-sp

# Custom count and price
filk-find-sp -n 10 --max-price 0.0000001

# Test mode
filk-find-sp --mock
```

Maintains a pool of verified storage provider candidates.

See [cmd/filk-find-sp/README.md](cmd/filk-find-sp/README.md) for details.

### Make storage deals

```bash
# Query sp_pool automatically
filk-make-deal mydata.car

# Pipe from filk-find-sp
filk-find-sp -n 5 | filk-make-deal mydata.car

# Specify providers explicitly
filk-make-deal --provider f01234,f05678 mydata.car
```

Creates storage deals with providers. Supports three input modes: stdin pipe, explicit providers, or automatic sp_pool query. See [cmd/filk-make-deal/README.md](cmd/filk-make-deal/README.md) for details.

## Database and State Management

filk uses a SQLite database to maintain state between tool invocations. By default, the database is created at:
- `~/.filk/config.db` for tool configuration
- `singularity.db.filtools` for provider and deal data (alongside your Singularity database)

### Database Location

You can configure the database location via:

1. **Environment variable:**
   ```bash
   export SINGULARITY_DB="/path/to/my/database.db"
   ```

2. **Config file** (`~/.filk/config.toml`):
   ```toml
   [singularity]
   database = "/path/to/my/database.db"
   ```

3. **Command-line flag:**
   ```bash
   filk-find-sp --config /path/to/config.toml
   ```

### How Tools Share State

The workflow typically looks like:

```bash
# 1. Create a CAR file
filk-make-car -o mydata.car /path/to/data/

# 2. Find SPs and pipe to deal maker (Unix-style composition)
filk-find-sp -n 5 | filk-make-deal mydata.car

# Or: Let filk-make-deal query sp_pool automatically
filk-make-deal --count 5 mydata.car
```

The database ensures:
- **filk-find-sp** manages an SP candidate pool with lifecycle tracking
- **filk-make-deal** consumes SPs from the pool and updates their status
- Deal success/failure updates SP status (3 strikes = deal_failed)
- Complete audit trail maintained in deals table

### Database Schema

The database contains these main tables:

- **`sp_pool`** - Storage provider working set with lifecycle tracking
  - Provider ID, status (candidate/in_use/active/deal_failed)
  - Deal attempt/success counters
  - Last crawl price, protocols, timestamps
  - Threshold-based failure detection (3 strikes)

- **`deals`** - Audit trail of all deal attempts
  - Provider ID, CAR file, piece CID
  - Success/failure status and error messages
  - Attempt timestamps

- **`crawl_results`** - Provider discovery metadata
  - Reachability, pricing, protocol support
  - Cached from filk-find-sp crawls

You can inspect the database with standard SQLite tools:
```bash
sqlite3 singularity.db.filtools
sqlite> SELECT provider_id, status, deal_attempts, deal_successes FROM sp_pool;
sqlite> SELECT provider_id, car_file, success, error_message FROM deals;
```

The database uses **WAL mode** for better concurrency, so you may see `.db-wal` and `.db-shm` files alongside the main database file.

## Documentation

- [Testing Guide](docs/TESTING.md) - How to run and write tests
- [Design Plans](docs/plans/) - Architecture and implementation plans

## Development

```bash
# Build all binaries
make build

# Run unit tests
make test

# Run integration tests (requires Singularity)
make test-integration

# Run end-to-end tests
make test-e2e

# Run all tests
make test-all
```

See [TESTING.md](docs/TESTING.md) for detailed testing information.

## Architecture

filk uses [Singularity](https://github.com/data-preservation-programs/singularity) libraries for CAR file generation and Filecoin primitives. Each tool is a standalone binary that can be used independently or in combination.

## Contributing

Contributions are welcome! Please see [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

MIT License - see [LICENSE](LICENSE) file for details.

## Related Projects

- [Singularity](https://github.com/data-preservation-programs/singularity) - Large-scale Filecoin onboarding platform
- [RIBS](https://github.com/lotus-web3/ribs) - Filecoin-native IPFS/IPLD blockstore
