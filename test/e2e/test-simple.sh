#!/bin/bash
#
# filk Simple Integration Test
#
# Prerequisites:
#   - Binaries built in ../../bin/
#   - Run from repository root: ./test/e2e/test-simple.sh
#
set -e

echo "🧪 filk Simple Integration Test"
echo "====================================="
echo ""

# Clean up
rm -rf /tmp/filtools-simple-test
rm -f ~/.filk/filtools.db*
mkdir -p /tmp/filtools-simple-test

# Create test data
echo "📁 Creating test data..."
echo "Test file 1" > /tmp/filtools-simple-test/file1.txt
echo "Test file 2" > /tmp/filtools-simple-test/file2.txt
mkdir -p /tmp/filtools-simple-test/subdir
echo "Test file 3" > /tmp/filtools-simple-test/subdir/file3.txt
echo "✅ Created 3 test files"

# Test 1: Create CAR file
echo ""
echo "📦 Test 1: filk-make-car"
cd /tmp/filtools-simple-test
$OLDPWD/../../bin/filk-make-car -o foo.car . 2>&1 | tee /tmp/car-output.txt

# Check if CAR was created 
CAR_FILE=$(ls *.car 2>/dev/null | head -1)
if [ -z "$CAR_FILE" ]; then
  # Try alternative name patterns
  CAR_FILE=$(ls ..car 2>/dev/null || echo "")
fi
if [ -z "$CAR_FILE" ]; then
  echo "❌ FAIL: No CAR file created"
  ls -la
  exit 1
fi
echo "✅ PASS: CAR file created: $CAR_FILE ($(stat -f%z "$CAR_FILE" 2>/dev/null || stat -c%s "$CAR_FILE") bytes)"

# Extract CIDs from output
DATA_CID=$(grep "Data CID:" /tmp/car-output.txt | awk '{print $3}')
PIECE_CID=$(grep "Piece CID:" /tmp/car-output.txt | awk '{print $3}')
echo "  Data CID: $DATA_CID"
echo "  Piece CID: $PIECE_CID"

# Test 2: Find providers (mock mode)
echo ""
echo "🔍 Test 2: filk-find-sp (mock mode)"
cd $OLDPWD
../../bin/filk-find-sp --mock --min-providers 3 2>&1 | tee /tmp/find-output.txt

# Check database (find the actual db file)
DB_FILE=$(ls ~/.filk/*.db* 2>/dev/null | grep -v 'wal\|shm' | head -1)
PROVIDER_COUNT=$(sqlite3 "$DB_FILE" "SELECT COUNT(*) FROM providers;" 2>/dev/null || echo "0")
if [ "$PROVIDER_COUNT" -ge 2 ]; then
  echo "✅ PASS: Found $PROVIDER_COUNT providers in database"
else
  echo "❌ FAIL: Expected at least 2 providers, got $PROVIDER_COUNT"
  exit 1
fi

# Test 3: Create deals (mock mode)
echo ""
echo "💼 Test 3: filk-make-deal (mock mode)"
../../bin/filk-make-deal --mock /tmp/filtools-simple-test/$CAR_FILE --count 2 2>&1 | tee /tmp/deal-output.txt

# Check database
DEAL_COUNT=$(sqlite3 "$DB_FILE" "SELECT COUNT(*) FROM deal_operations;" 2>/dev/null || echo "0")
if [ "$DEAL_COUNT" -ge 2 ]; then
  echo "✅ PASS: Created $DEAL_COUNT deals in database"
else
  echo "❌ FAIL: Expected at least 2 deals, got $DEAL_COUNT"
  exit 1
fi

# Summary
echo ""
echo "📊 Database Summary"
echo "==================="
echo ""
echo "Providers:"
sqlite3 "$DB_FILE" "SELECT provider_id, printf('%.10f', ask_price_per_gib_epoch), verified_deals_supported FROM providers LIMIT 5;"
echo ""
echo "Deals:"
sqlite3 "$DB_FILE" "SELECT id, piece_cid, provider_id, state FROM deal_operations;"

echo ""
echo "✅ All integration tests passed!"
echo ""
echo "Test artifacts:"
echo "  CAR file: /tmp/filtools-simple-test/$CAR_FILE"
echo "  Database: $DB_FILE"
echo "  Logs: /tmp/*-output.txt"
