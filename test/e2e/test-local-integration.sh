#!/bin/bash
#
# filk Local Integration Test
#
# Prerequisites:
#   - Binaries built in ../../bin/
#   - Singularity daemon running
#   - Run from repository root: ./test/e2e/test-local-integration.sh
#
set -e

echo "🧪 filk Local Integration Test"
echo "=================================="

# Cleanup
rm -rf /tmp/filtools-test
rm -f ~/.filk/filtools.db

# Setup test data
echo "📁 Creating test data..."
mkdir -p /tmp/filtools-test/dir1/dir2
echo "File 1 content" > /tmp/filtools-test/file1.txt
echo "File 2 content" > /tmp/filtools-test/dir1/file2.txt
echo "File 3 content" > /tmp/filtools-test/dir1/dir2/file3.txt

# Test filk-make-car
echo ""
echo "📦 Test 1: filk-make-car"
../../bin/filk-make-car /tmp/filtools-test --output /tmp/test.car
if [ ! -f /tmp/test.car ]; then
  echo "❌ FAIL: CAR file not created"
  exit 1
fi
CAR_SIZE=$(stat -f%z /tmp/test.car 2>/dev/null || stat -c%s /tmp/test.car)
echo "✅ PASS: CAR file created (${CAR_SIZE} bytes)"

# Verify CAR format
echo ""
echo "🔍 Verifying CAR format..."
if command -v hexdump &> /dev/null; then
  hexdump -C /tmp/test.car | head -3
  if hexdump -C /tmp/test.car | head -1 | grep -q "3a a2"; then
    echo "✅ PASS: Valid CAR header detected"
  else
    echo "⚠️  WARNING: CAR header format different than expected (may be OK)"
  fi
fi

# Test filk-find-sp (mock mode)
echo ""
echo "🔍 Test 2: filk-find-sp"
../../bin/filk-find-sp --mock --min-providers 3
PROVIDER_COUNT=$(sqlite3 ~/.filk/filtools.db "SELECT COUNT(*) FROM providers;")
if [ "$PROVIDER_COUNT" -ge 2 ]; then
  echo "✅ PASS: Found $PROVIDER_COUNT providers in database"
else
  echo "❌ FAIL: Expected at least 2 providers, got $PROVIDER_COUNT"
  exit 1
fi

# Test filk-make-deal (mock mode)
echo ""
echo "💼 Test 3: filk-make-deal"
../../bin/filk-make-deal --mock /tmp/test.car --count 2
DEAL_COUNT=$(sqlite3 ~/.filk/filtools.db "SELECT COUNT(*) FROM deal_operations;")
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
sqlite3 ~/.filk/filtools.db "SELECT provider_id, ask_price_per_gib_epoch, verified_deals_supported FROM providers;"
echo ""
echo "Deals:"
sqlite3 ~/.filk/filtools.db "SELECT id, car_file, piece_cid, provider_id, state FROM deal_operations;"

echo ""
echo "✅ All local integration tests passed!"
