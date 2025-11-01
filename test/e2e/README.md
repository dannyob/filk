# End-to-End Tests

E2E tests verify the complete workflow by executing the actual built binaries.

## Running E2E Tests

```bash
# Build binaries first
make build

# Run E2E tests
go test -tags=e2e -v ./test/e2e/...

# Or use make target
make test-e2e
```

## Prerequisites

- **Built binaries** in `bin/` directory
- For full workflow tests: Singularity daemon running (optional for basic tests)

## Test Structure

- `e2e_test.go` - Basic end-to-end tests using Go test framework
- `test-simple.sh` - Shell script for simple integration testing
- `test-local-integration.sh` - Full local workflow test requiring Singularity

## Writing E2E Tests

All E2E test files must:

1. Include the build tag: `//go:build e2e`
2. Check for binary existence before running tests
3. Execute actual binaries via `exec.Command`
4. Use `t.TempDir()` for test data
5. Clean up all resources

Example:

```go
//go:build e2e

package e2e

import (
    "os/exec"
    "testing"
)

func TestMyTool(t *testing.T) {
    cmd := exec.Command("../../bin/filk-make-car", "--help")
    output, err := cmd.CombinedOutput()
    if err != nil {
        t.Fatalf("Command failed: %v\n%s", err, output)
    }
    // ... verify output ...
}
```

## Shell Scripts

The shell scripts provide alternative testing approaches:

- **test-simple.sh** - Quick smoke test, can run without Singularity
- **test-local-integration.sh** - Complete workflow test

Run from repository root:
```bash
./test/e2e/test-simple.sh
./test/e2e/test-local-integration.sh
```
