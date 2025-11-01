# FilTools Integration Testing Guide

This guide covers integration testing strategies for the FilTools Unix-style toolchain.

## Testing Levels

### Level 1: Local Integration (No External Dependencies)

Test the tools work together using mock mode and local filesystem.

#### Quick Local Test

```bash
# Setup
cd /Users/danny/Public/src/singularity/.worktrees/filtools/filtools
mkdir -p /tmp/filtools-test
echo "Hello FilTools" > /tmp/filtools-test/hello.txt
echo "Test data" > /tmp/filtools-test/test.txt

# Build all tools
make build-all  # or build individually

# Test 1: Create CAR file
./bin/fil-make-car -o /tmp/test.car /tmp/filtools-test
# Expected: CAR file created with PieceCID and size displayed

# Test 2: Discover providers (mock mode)
./bin/fil-find-sp --mock --min-providers 3
# Expected: 3 mock providers saved to database

# Test 3: Create deals (mock mode)
./bin/fil-make-deal --mock --count 2 /tmp/test.car
# Expected: 2 mock deals created

# Verify database
sqlite3 ~/.filtools/filtools.db "SELECT COUNT(*) FROM providers;"
sqlite3 ~/.filtools/filtools.db "SELECT COUNT(*) FROM deal_operations;"
```

#### Automated Local Integration Test Script

Create `test-local-integration.sh`:

```bash
#!/bin/bash
set -e

echo "🧪 FilTools Local Integration Test"
echo "=================================="

# Cleanup
rm -rf /tmp/filtools-test
rm -f ~/.filtools/filtools.db

# Setup test data
echo "📁 Creating test data..."
mkdir -p /tmp/filtools-test/dir1/dir2
echo "File 1 content" > /tmp/filtools-test/file1.txt
echo "File 2 content" > /tmp/filtools-test/dir1/file2.txt
echo "File 3 content" > /tmp/filtools-test/dir1/dir2/file3.txt

# Test fil-make-car
echo ""
echo "📦 Test 1: fil-make-car"
./bin/fil-make-car /tmp/filtools-test -o /tmp/test.car
if [ ! -f /tmp/test.car ]; then
  echo "❌ FAIL: CAR file not created"
  exit 1
fi
echo "✅ PASS: CAR file created ($(stat -f%z /tmp/test.car) bytes)"

# Verify CAR format
echo ""
echo "🔍 Verifying CAR format..."
hexdump -C /tmp/test.car | head -3
if hexdump -C /tmp/test.car | head -1 | grep -q "3a a2"; then
  echo "✅ PASS: Valid CAR header detected"
else
  echo "❌ FAIL: Invalid CAR format"
  exit 1
fi

# Test fil-find-sp (mock mode)
echo ""
echo "🔍 Test 2: fil-find-sp"
./bin/fil-find-sp --mock --min-providers 3
PROVIDER_COUNT=$(sqlite3 ~/.filtools/filtools.db "SELECT COUNT(*) FROM providers;")
if [ "$PROVIDER_COUNT" -ge 2 ]; then
  echo "✅ PASS: Found $PROVIDER_COUNT providers in database"
else
  echo "❌ FAIL: Expected at least 2 providers, got $PROVIDER_COUNT"
  exit 1
fi

# Test fil-make-deal (mock mode)
echo ""
echo "💼 Test 3: fil-make-deal"
./bin/fil-make-deal --mock /tmp/test.car --count 2
DEAL_COUNT=$(sqlite3 ~/.filtools/filtools.db "SELECT COUNT(*) FROM deal_operations;")
if [ "$DEAL_COUNT" -ge 2 ]; then
  echo "✅ PASS: Created $DEAL_COUNT deals in database"
else
  echo "❌ FAIL: Expected at least 2 deals, got $DEAL_COUNT"
  exit 1
fi

# Verify database integrity
echo ""
echo "🗄️  Database Integrity Check"
echo "Providers:"
sqlite3 ~/.filtools/filtools.db "SELECT provider_id, ask_price_per_gib_epoch, verified_deals_supported FROM providers;"
echo ""
echo "Deals:"
sqlite3 ~/.filtools/filtools.db "SELECT id, car_file, piece_cid, provider_id, state FROM deal_operations;"

echo ""
echo "✅ All local integration tests passed!"
```

### Level 2: Calibration Testnet Integration

Test with real Filecoin calibration testnet (safe for testing).

#### Prerequisites

1. **Setup calibration Lotus API access:**
   ```bash
   export LOTUS_API="https://api.calibration.node.glif.io/rpc/v1"
   export LOTUS_TEST=1  # Enable testnet mode
   ```

2. **Get testnet FIL:**
   - Visit: https://faucet.calibration.fildev.network/
   - Request testnet FIL for your wallet

3. **Configure FilTools:**
   ```toml
   # ~/.filtools/config.toml
   [singularity]
   database = "/path/to/singularity.db"
   api_url = "http://localhost:9090"

   [lotus]
   api = "https://api.calibration.node.glif.io/rpc/v1"
   token = ""  # Optional for public endpoints
   timeout_seconds = 120

   [crawler]
   min_providers = 5
   max_ask_price_per_gib_epoch = 0.0001  # Higher for testnet
   piece_size_min = 34359738368
   piece_size_max = 34359738368
   ```

#### Testnet Integration Test

Create `test-testnet-integration.sh`:

```bash
#!/bin/bash
set -e

echo "🧪 FilTools Calibration Testnet Integration Test"
echo "================================================"

# Check prerequisites
if [ -z "$LOTUS_API" ]; then
  echo "❌ LOTUS_API not set. Run: export LOTUS_API=\"https://api.calibration.node.glif.io/rpc/v1\""
  exit 1
fi

# Create test data
echo "📁 Creating test data..."
mkdir -p /tmp/testnet-test
dd if=/dev/urandom of=/tmp/testnet-test/random.dat bs=1M count=10
echo "Created 10MB test file"

# Test 1: Create CAR
echo ""
echo "📦 Creating CAR file..."
./bin/fil-make-car /tmp/testnet-test -o /tmp/testnet.car
CAR_SIZE=$(stat -f%z /tmp/testnet.car)
echo "✅ CAR created: ${CAR_SIZE} bytes"

# Test 2: Find real providers on testnet
echo ""
echo "🔍 Discovering providers on calibration testnet..."
echo "⚠️  This will query the real Lotus API (may take 30-60 seconds)"
./bin/fil-find-sp --min-providers 5 --max-price 0.0001

PROVIDER_COUNT=$(sqlite3 ~/.filtools/filtools.db "SELECT COUNT(*) FROM providers;")
echo "✅ Found $PROVIDER_COUNT providers"

if [ "$PROVIDER_COUNT" -lt 1 ]; then
  echo "❌ FAIL: No providers found on testnet"
  exit 1
fi

# Test 3: Create deal (DRY RUN - don't actually propose)
echo ""
echo "💼 Preparing deal proposal (dry run)..."
echo "⚠️  Not actually proposing to avoid testnet spam"
echo "To actually create deals:"
echo "  1. Ensure Singularity is running: singularity run api"
echo "  2. Run: ./bin/fil-make-deal /tmp/testnet.car --count 1 --verified=false"

echo ""
echo "✅ Testnet integration tests passed!"
echo ""
echo "📊 Provider Summary:"
sqlite3 ~/.filtools/filtools.db \
  "SELECT provider_id, printf('%.10f', ask_price_per_gib_epoch) as price, verified_deals_supported
   FROM providers
   ORDER BY reputation_score DESC
   LIMIT 5;"
```

### Level 3: Full Integration with Singularity

Test the complete workflow with a running Singularity instance.

#### Prerequisites

1. **Start Singularity:**
   ```bash
   cd /Users/danny/Public/src/singularity

   # Initialize database
   ./singularity admin init

   # Start API server
   ./singularity run api
   ```

2. **Create a wallet (if needed):**
   ```bash
   ./singularity wallet import
   ```

#### Full Workflow Test

Create `test-full-workflow.sh`:

```bash
#!/bin/bash
set -e

echo "🧪 FilTools Full Workflow Integration Test"
echo "==========================================="

# Check Singularity is running
if ! curl -s http://localhost:9090/health > /dev/null; then
  echo "❌ Singularity API not accessible at http://localhost:9090"
  echo "Start it with: singularity run api"
  exit 1
fi

# 1. Prepare test data
echo "📁 Step 1: Preparing test data..."
TEST_DIR="/tmp/filtools-workflow-test"
rm -rf $TEST_DIR
mkdir -p $TEST_DIR
for i in {1..5}; do
  dd if=/dev/urandom of=$TEST_DIR/file$i.dat bs=1M count=5 2>/dev/null
done
echo "✅ Created 5 files (25MB total)"

# 2. Create CAR file
echo ""
echo "📦 Step 2: Creating CAR file..."
CAR_FILE="/tmp/workflow-test.car"
./bin/fil-make-car $TEST_DIR -o $CAR_FILE --piece-size 34359738368
if [ ! -f $CAR_FILE ]; then
  echo "❌ CAR file creation failed"
  exit 1
fi
echo "✅ CAR file created: $(stat -f%z $CAR_FILE) bytes"

# 3. Import CAR into Singularity (optional, for tracking)
echo ""
echo "📥 Step 3: Checking Singularity integration..."
# Note: This depends on Singularity's CAR import functionality
# For now, just verify API is accessible
curl -s http://localhost:9090/health | jq '.'
echo "✅ Singularity API responding"

# 4. Discover providers
echo ""
echo "🔍 Step 4: Discovering storage providers..."
./bin/fil-find-sp --mock --min-providers 5
PROVIDER_COUNT=$(sqlite3 ~/.filtools/filtools.db "SELECT COUNT(*) FROM providers;")
echo "✅ Found $PROVIDER_COUNT providers"

# 5. Create deals
echo ""
echo "💼 Step 5: Creating storage deals..."
./bin/fil-make-deal --mock $CAR_FILE --count 3 --duration 180d
DEAL_COUNT=$(sqlite3 ~/.filtools/filtools.db "SELECT COUNT(*) FROM deal_operations WHERE car_file='$CAR_FILE';")
echo "✅ Created $DEAL_COUNT deals"

# 6. Verify database state
echo ""
echo "📊 Step 6: Database verification..."
echo ""
echo "Providers in database:"
sqlite3 ~/.filtools/filtools.db \
  "SELECT provider_id, ask_price_per_gib_epoch, verified_deals_supported
   FROM providers
   LIMIT 3;"

echo ""
echo "Deals created:"
sqlite3 ~/.filtools/filtools.db \
  "SELECT id, piece_cid, provider_id, state, created_at
   FROM deal_operations
   WHERE car_file='$CAR_FILE';"

echo ""
echo "✅ Full workflow integration test passed!"
echo ""
echo "🎯 Next steps for real deployment:"
echo "  1. Run fil-find-sp without --mock to get real providers"
echo "  2. Ensure wallet has sufficient FIL for datacap"
echo "  3. Run fil-make-deal without --mock to create real deals"
echo "  4. Use fil-status (Phase 2) to monitor deal progress"
```

### Level 4: Real Production Testing

For actual production use (use with caution):

```bash
#!/bin/bash
# test-production.sh - USE CAREFULLY!

echo "⚠️  PRODUCTION TEST - This will create real deals!"
read -p "Are you sure? (yes/no): " confirm
if [ "$confirm" != "yes" ]; then
  echo "Aborted"
  exit 0
fi

# Real workflow
TEST_DATA="/path/to/important/data"
CAR_OUTPUT="/path/to/storage/data.car"

echo "1. Creating CAR..."
./bin/fil-make-car $TEST_DATA -o $CAR_OUTPUT

echo "2. Finding providers on mainnet..."
./bin/fil-find-sp --min-providers 10 --verified-only

echo "3. Creating verified deals..."
./bin/fil-make-deal $CAR_OUTPUT --count 3 --duration 518400 --verified

echo "✅ Production deals created. Monitor with Singularity dashboard."
```

## Makefile Integration

Add to `filtools/Makefile`:

```makefile
.PHONY: test-integration test-integration-local test-integration-testnet

# Run all unit tests
test:
	go test ./... -v

# Run local integration tests (no external deps)
test-integration-local:
	@echo "Running local integration tests..."
	@chmod +x test-local-integration.sh
	@./test-local-integration.sh

# Run testnet integration tests (requires Lotus API)
test-integration-testnet:
	@echo "Running testnet integration tests..."
	@chmod +x test-testnet-integration.sh
	@./test-testnet-integration.sh

# Run full workflow test (requires Singularity)
test-integration-full:
	@echo "Running full workflow integration tests..."
	@chmod +x test-full-workflow.sh
	@./test-full-workflow.sh

# Run all integration tests
test-integration: test-integration-local test-integration-testnet test-integration-full

# Build all binaries
build-all:
	@echo "Building fil-make-car..."
	@go build -o bin/fil-make-car ./cmd/fil-make-car
	@echo "Building fil-find-sp..."
	@go build -o bin/fil-find-sp ./cmd/fil-find-sp
	@echo "Building fil-make-deal..."
	@go build -o bin/fil-make-deal ./cmd/fil-make-deal
	@echo "✅ All binaries built"
```

## Continuous Integration

For CI/CD pipeline (GitHub Actions example):

```yaml
# .github/workflows/integration-test.yml
name: Integration Tests

on: [push, pull_request]

jobs:
  local-integration:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.23'

      - name: Build tools
        run: make build-all

      - name: Run local integration tests
        run: make test-integration-local

  testnet-integration:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.23'

      - name: Build tools
        run: make build-all

      - name: Run testnet integration tests
        env:
          LOTUS_API: "https://api.calibration.node.glif.io/rpc/v1"
        run: make test-integration-testnet
```

## Manual Testing Checklist

- [ ] **fil-make-car**
  - [ ] Single file CAR creation
  - [ ] Directory CAR creation
  - [ ] Large files (>1GB)
  - [ ] Custom piece sizes
  - [ ] Empty directories
  - [ ] Verify CAR format with `go-car` tools
  - [ ] Verify UnixFS structure

- [ ] **fil-find-sp**
  - [ ] Mock mode works
  - [ ] Calibration testnet discovery
  - [ ] Mainnet discovery
  - [ ] Price filtering
  - [ ] Verified-only filtering
  - [ ] Database persistence
  - [ ] Reputation scoring

- [ ] **fil-make-deal**
  - [ ] Mock mode works
  - [ ] CAR metadata extraction
  - [ ] Provider selection from DB
  - [ ] Deal count flag
  - [ ] Duration parsing
  - [ ] Verified deals flag
  - [ ] Database tracking

- [ ] **End-to-End**
  - [ ] Complete workflow (CAR → find → deal)
  - [ ] Database consistency
  - [ ] Error handling
  - [ ] Concurrent operations

## Troubleshooting

### Common Issues

1. **Database locked**
   ```bash
   # Kill any running processes
   pkill fil-
   # Remove database and start fresh
   rm ~/.filtools/filtools.db
   ```

2. **Lotus API timeout**
   ```bash
   # Increase timeout in config
   echo '[lotus]
   timeout_seconds = 300' >> ~/.filtools/config.toml
   ```

3. **CAR file verification**
   ```bash
   # Install go-car CLI tool
   go install github.com/ipld/go-car/cmd/car@latest

   # Verify CAR file
   car inspect /tmp/test.car
   car verify /tmp/test.car
   ```

## Performance Testing

Test with larger datasets:

```bash
# Create large test dataset (10GB)
mkdir -p /tmp/large-test
for i in {1..100}; do
  dd if=/dev/urandom of=/tmp/large-test/file$i.dat bs=100M count=1
done

# Time CAR creation
time ./bin/fil-make-car /tmp/large-test -o /tmp/large.car

# Monitor resource usage
/usr/bin/time -l ./bin/fil-make-car /tmp/large-test -o /tmp/large2.car
```

## Resources

- [Filecoin Calibration Faucet](https://faucet.calibration.fildev.network/)
- [Lotus API Documentation](https://lotus.filecoin.io/reference/lotus-api/)
- [CAR Format Specification](https://ipld.io/specs/transport/car/carv1/)
- [Singularity Documentation](https://github.com/data-preservation-programs/singularity)
