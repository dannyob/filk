# Integration Tests

Integration tests verify that filk components work correctly with Singularity packages.

## Running Integration Tests

```bash
# Run all integration tests
go test -tags=integration ./test/integration/...

# Run with verbose output
go test -tags=integration -v ./test/integration/...

# Skip in short mode
go test -short ./test/integration/...  # These tests will be skipped
```

## Prerequisites

- Singularity packages must be available (via go.mod)
- No running daemons required for these tests
- Tests use real Singularity code but with test data

## Test Structure

- `car_test.go` - CAR file generation tests
- `provider_test.go` - Storage provider discovery tests (planned)
- `deal_test.go` - Deal creation tests (planned)

## Writing Integration Tests

All integration test files must:

1. Include the build tag: `//go:build integration`
2. Skip when running in short mode: `if testing.Short() { t.Skip() }`
3. Use `internal/testutil` helpers for common operations
4. Clean up resources with `t.TempDir()` or `t.Cleanup()`

Example:

```go
//go:build integration

package integration

import (
    "testing"
    "github.com/dannyob/filk/internal/testutil"
)

func TestExample(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test in short mode")
    }

    dir := testutil.CreateTestDirectory(t)
    // ... test logic ...
}
```
