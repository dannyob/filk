# FilTools Repository Separation Plan

**Date:** 2025-10-29
**Goal:** Extract FilTools from Singularity repository into standalone project at `github.com/dannyob/filk`

**Strategy:** Create new repository with FilTools as independent project that imports Singularity as Go module dependency. This maintains current functionality while enabling independent evolution and future option to move to upstream libraries if needed.

**Note:** The new repository and module will be called `filk` (short, memorable name for Filecoin toolkit).

---

## Overview

### Current State
- FilTools code lives in `filtools/` subdirectory of Singularity repo
- Has own `go.mod` with `replace` directive pointing to parent Singularity
- Test scripts and CAR files scattered in repository root
- Development branch `feature/filtools-unix-tools` with mixed commits
- Built binaries in both `bin/` and `filtools/bin/`

### Target State
- New repository: `github.com/dannyob/filk`
- Module name: `github.com/dannyob/filk`
- Imports Singularity as standard Go dependency (no replace directive)
- Go best practice testing structure with unit/integration/e2e separation
- Clean separation of concerns with proper Go project layout
- Professional CI/CD setup

### Why Separate Repository?
1. **Independent Evolution:** FilTools and Singularity can release on different schedules
2. **Clear Identity:** FilTools becomes its own project with distinct purpose
3. **Future Flexibility:** Can migrate to upstream libraries (ipld/go-car, ipfs/boxo) if codebases diverge
4. **Better Development:** Separate issue tracking, PRs, and release management

---

## Phase 1: Repository Setup

### Task 1.1: Create New GitHub Repository

**Actions:**
1. **USER ACTION:** Create repository `github.com/dannyob/filk` via GitHub web UI
2. Initialize with basic files:
   - README.md (brief description, link to full docs later)
   - LICENSE (match Singularity license: MIT or Apache 2.0)
   - .gitignore for Go projects
3. Set repository description: "Unix-style command-line tools for Filecoin onboarding"
4. Add topics: `filecoin`, `ipfs`, `cli`, `golang`, `car-files`

**Verification:**
- Repository accessible at https://github.com/dannyob/filk
- Clean initial commit with just README, LICENSE, .gitignore

---

### Task 1.2: Create Directory Structure

**Directory Layout:**
```
filk/
├── .github/
│   └── workflows/
│       └── test.yml           # CI/CD pipeline
├── cmd/
│   ├── filk-make-car/         # CAR generation tool
│   ├── filk-find-sp/          # Storage provider discovery
│   └── filk-make-deal/        # Deal creation tool
├── internal/
│   └── testutil/              # Shared test utilities
├── test/
│   ├── integration/           # Integration tests
│   └── e2e/                   # End-to-end tests
├── testdata/                  # Test fixtures
├── docs/
│   ├── plans/                 # Design documents
│   └── TESTING.md            # Testing guide
├── bin/                       # Built binaries (gitignored)
├── .gitignore
├── go.mod
├── go.sum
├── LICENSE
├── Makefile
└── README.md
```

**Actions:**
1. Create all directories
2. Add `.gitkeep` files to empty directories that should exist in git
3. Update `.gitignore` to exclude:
   - `/bin/*`
   - `*.car`
   - `coverage.out`
   - `coverage.html`
   - `*.db`
   - `*.test`

**Verification:**
- Run `tree` command shows proper structure
- Git status shows only tracked directories

---

### Task 1.3: Initialize Go Module

**go.mod content:**
```go
module github.com/dannyob/filk

go 1.25.3

require (
    github.com/data-preservation-programs/singularity v0.5.17
    github.com/urfave/cli/v2 v2.27.7
    github.com/filecoin-project/lotus v1.34.1
    github.com/filecoin-project/go-address v1.2.0
    github.com/filecoin-project/go-fil-commcid v0.3.1
    github.com/filecoin-project/go-fil-commp-hashhash v0.2.1-0.20230811065821-2e9c683db589
    github.com/filecoin-project/go-state-types v0.17.0
    github.com/ipfs/go-cid v0.5.0
    github.com/ipld/go-car/v2 v2.15.0
)
```

**Actions:**
1. Create `go.mod` with module path `github.com/dannyob/filk`
2. DO NOT include `replace` directive
3. Specify minimum Go version (1.25.3 or later)
4. Run `go mod tidy` after copying code

**Verification:**
- `go mod verify` succeeds
- `go list -m all` shows Singularity as external dependency
- No `replace` directives present

---

## Phase 2: Code Migration

### Task 2.1: Copy FilTools Code

**Source → Destination:**
- `filtools/cmd/fil-make-car/` → `cmd/filk-make-car/`
- `filtools/cmd/fil-find-sp/` → `cmd/filk-find-sp/`
- `filtools/cmd/fil-make-deal/` → `cmd/filk-make-deal/`

**Actions:**
1. Copy all `.go` files from `filtools/cmd/` to new `cmd/`
2. Preserve directory structure exactly
3. Update import paths in all files:
   - Remove any relative imports
   - Change `github.com/data-preservation-programs/singularity/filtools/...` to `github.com/dannyob/filk/...`

**Verification:**
- `go build ./cmd/...` succeeds
- No compilation errors
- All three binaries build successfully

---

### Task 2.2: Migrate Documentation

**Source → Destination:**
- `docs/plans/2025-10-28-filtools-*.md` → `docs/plans/`
- `TESTING.md` → `docs/TESTING.md`

**Actions:**
1. Copy all FilTools-specific design documents
2. Create new `README.md` with:
   - Project description
   - Installation instructions
   - Quick start examples
   - Link to docs/
3. Update `docs/TESTING.md` to reflect new repository structure

**Verification:**
- All documentation renders correctly on GitHub
- Links between documents work
- Code examples in docs use correct paths

---

### Task 2.3: Migrate Test Scripts

**Source → Destination:**
- `test-simple.sh` → `test/e2e/test-simple.sh`
- `test-local-integration.sh` → `test/e2e/test-local-integration.sh`

**Actions:**
1. Copy shell scripts to `test/e2e/`
2. Update scripts to reference new binary paths and tool names (`../../bin/filk-make-car`)
3. Make scripts executable: `chmod +x test/e2e/*.sh`
4. Add script documentation headers explaining prerequisites

**Verification:**
- Scripts run successfully after `make build`
- CAR files generated correctly
- Clean up test artifacts after run

---

## Phase 3: Testing Infrastructure

### Task 3.1: Restructure Unit Tests

**Go Testing Best Practices:**
- Unit tests live in same package as code: `*_test.go`
- Use build tags for integration/e2e: `//go:build integration`
- Test data in `testdata/` (Go convention)

**Actions:**
1. Keep existing `*_test.go` files next to implementation
2. Add `internal/testutil/` package with helpers:
   ```go
   // internal/testutil/helpers.go
   func CreateTempDir(t *testing.T) string { ... }
   func CreateTestFile(t *testing.T, path, content string) { ... }
   func AssertFileExists(t *testing.T, path string) { ... }
   ```
3. Create `testdata/` with sample files for tests
4. Update tests to use `testdata/` and `testutil`

**Verification:**
- `go test ./cmd/...` runs unit tests successfully
- No external dependencies required for unit tests
- Tests use `t.TempDir()` for temporary files

---

### Task 3.2: Create Integration Test Suite

**Structure:**
```
test/integration/
├── car_test.go         # CAR generation integration tests
├── provider_test.go    # Provider discovery tests
├── deal_test.go        # Deal creation tests
└── testdata/           # Integration-specific fixtures
```

**Template:**
```go
//go:build integration

package integration

import (
    "testing"
    "github.com/dannyob/filk/internal/testutil"
)

func TestCARGenerationWithSingularity(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test in short mode")
    }

    // Test actual Singularity integration
}
```

**Actions:**
1. Create integration test files with `//go:build integration` tag
2. Tests use real Singularity packages (no mocks)
3. Add README in `test/integration/` explaining setup requirements
4. Create fixtures in `test/integration/testdata/`

**Verification:**
- `go test -tags=integration ./test/integration/...` succeeds
- Tests skip in `go test -short` mode
- Clear error messages when prerequisites missing

---

### Task 3.3: Create E2E Test Suite

**Structure:**
```
test/e2e/
├── e2e_test.go         # End-to-end workflow tests
├── test-simple.sh      # Simple integration test
├── test-local-integration.sh
└── README.md           # Setup instructions
```

**Template:**
```go
//go:build e2e

package e2e

import (
    "os/exec"
    "testing"
)

func TestFullWorkflow(t *testing.T) {
    // Requires binaries built and Singularity running
    cmd := exec.Command("../../bin/filk-make-car", "-o", "test.car", "testdata/")
    output, err := cmd.CombinedOutput()
    if err != nil {
        t.Fatalf("Command failed: %v\n%s", err, output)
    }
}
```

**Actions:**
1. Create E2E test files with `//go:build e2e` tag
2. Tests execute actual binaries via `exec.Command`
3. Create comprehensive E2E test covering full workflow:
   - Create CAR → Find providers → Make deal
4. Add setup/teardown helpers for test environment

**Verification:**
- `go test -tags=e2e ./test/e2e/...` succeeds
- Tests require compiled binaries (fail gracefully if missing)
- Clean up all test artifacts after run

---

### Task 3.4: Create Makefile

**Makefile targets:**
```makefile
.PHONY: build test test-unit test-integration test-e2e test-all clean coverage

# Build all binaries
build:
	@mkdir -p bin
	go build -o bin/filk-make-car ./cmd/filk-make-car
	go build -o bin/filk-find-sp ./cmd/filk-find-sp
	go build -o bin/filk-make-deal ./cmd/filk-make-deal

# Install to $GOPATH/bin
install:
	go install ./cmd/...

# Unit tests only (fast, no external dependencies)
test: test-unit

test-unit:
	go test ./cmd/... ./internal/...

# Integration tests (require Singularity packages)
test-integration:
	go test -tags=integration ./test/integration/...

# E2E tests (require built binaries)
test-e2e: build
	go test -tags=e2e -v ./test/e2e/...

# Run all tests
test-all: test-unit test-integration test-e2e

# Coverage report
coverage:
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Clean build artifacts
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -f *.car
	find . -name "*.test" -delete

# Lint code
lint:
	golangci-lint run

# Format code
fmt:
	go fmt ./...
	goimports -w .
```

**Actions:**
1. Create Makefile with all targets
2. Test each target individually
3. Document any prerequisites (golangci-lint, goimports)

**Verification:**
- `make build` creates binaries in `bin/`
- `make test` runs unit tests only
- `make test-all` runs complete test suite
- `make clean` removes all artifacts

---

## Phase 4: CI/CD Setup

### Task 4.1: GitHub Actions - Unit Tests

**File:** `.github/workflows/test.yml`

```yaml
name: Tests

on:
  push:
    branches: [ main ]
  pull_request:
    branches: [ main ]

jobs:
  unit:
    name: Unit Tests
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: '1.25'

      - name: Download dependencies
        run: go mod download

      - name: Run unit tests
        run: make test-unit

      - name: Upload coverage
        uses: codecov/codecov-action@v4
        with:
          files: ./coverage.out

  integration:
    name: Integration Tests
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: '1.25'

      - name: Run integration tests
        run: make test-integration

  e2e:
    name: E2E Tests
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: '1.25'

      - name: Build binaries
        run: make build

      - name: Run E2E tests
        run: make test-e2e

  lint:
    name: Lint
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - uses: actions/setup-go@v5
        with:
          go-version: '1.25'

      - name: golangci-lint
        uses: golangci/golangci-lint-action@v6
```

**Actions:**
1. Create `.github/workflows/test.yml`
2. Test workflow by pushing to branch
3. Configure codecov.io for coverage reports (optional)

**Verification:**
- All jobs pass on push to main
- PRs show test status
- Coverage reports generated (if configured)

---

## Phase 5: Documentation & Finalization

### Task 5.1: Write Comprehensive README

**README.md sections:**
1. **Introduction:** What is FilTools, why it exists
2. **Features:** List of tools and capabilities
3. **Installation:**
   - Go install: `go install github.com/dannyob/filk/cmd/...@latest`
   - Build from source: `make build && make install`
4. **Prerequisites:** Singularity daemon, Lotus API access
5. **Quick Start:** Example workflow
6. **Documentation:** Links to docs/
7. **Contributing:** How to contribute
8. **License:** License information

**Actions:**
1. Write comprehensive README.md
2. Add badges: build status, Go version, license
3. Include example commands with output
4. Link to detailed documentation

**Verification:**
- README renders correctly on GitHub
- All links work
- Examples are accurate and testable

---

### Task 5.2: Create CONTRIBUTING.md

**Contents:**
- Development setup instructions
- Running tests locally
- Code style guidelines
- PR process
- Issue reporting guidelines

**Actions:**
1. Create CONTRIBUTING.md based on Go best practices
2. Include testing requirements for PRs
3. Explain build tag usage

**Verification:**
- New contributors can follow setup instructions
- Testing process is clear

---

### Task 5.3: First Release

**Actions:**
1. Tag first release: `v0.1.0`
2. Create GitHub release with:
   - Release notes summarizing current state
   - Link to documentation
   - Note about Singularity dependency
3. Build binaries for common platforms:
   - linux/amd64
   - darwin/amd64
   - darwin/arm64

**Verification:**
- Release tagged in git
- Binaries available in GitHub releases
- `go install github.com/dannyob/filk/cmd/filk-make-car@v0.1.0` works

---

## Phase 6: Cleanup Old Repository

### Task 6.1: Archive Feature Branch

**Actions:**
1. In Singularity repo, document that FilTools moved to separate repo
2. Add note to branch description with link to new repo
3. Do NOT merge or delete branch - preserve history for reference
4. Optionally: Add deprecation notice to `filtools/README.md` pointing to new repo

**Verification:**
- Branch clearly marked as archived
- Link to new repository is prominent

---

## Testing Checklist

After migration, verify:

- [ ] `go build ./cmd/...` succeeds with no errors
- [ ] `make test-unit` passes (unit tests)
- [ ] `make test-integration` passes (integration tests)
- [ ] `make test-e2e` passes (end-to-end tests)
- [ ] All three binaries execute without errors
- [ ] `filk-make-car` creates valid CAR files
- [ ] `filk-find-sp` queries providers successfully
- [ ] `filk-make-deal` creates deals (with test setup)
- [ ] GitHub Actions CI passes
- [ ] Documentation is complete and accurate
- [ ] `go install github.com/dannyob/filk/cmd/...@latest` works

---

## Rollback Plan

If issues arise:

1. **Problem:** Dependency resolution failures
   - **Solution:** Pin Singularity to specific version: `require github.com/data-preservation-programs/singularity v0.5.17`

2. **Problem:** Import path issues
   - **Solution:** Use `gofmt -w -r 'old -> new' .` to batch update imports

3. **Problem:** Tests fail in new repo
   - **Solution:** Reference working code in old branch, compare test setup

4. **Problem:** CI/CD issues
   - **Solution:** Test GitHub Actions locally with `act` tool before pushing

---

## Success Criteria

Migration is successful when:

1. ✅ New repository has clean, professional structure
2. ✅ All code builds and runs without errors
3. ✅ Three-tier testing (unit/integration/e2e) works correctly
4. ✅ CI/CD passes on all commits
5. ✅ Documentation is complete and helpful
6. ✅ Can install tools via `go install`
7. ✅ First release (v0.1.0) is published
8. ✅ No dependency on local Singularity checkout

---

## Timeline Estimate

- **Phase 1 (Setup):** 1-2 hours
- **Phase 2 (Migration):** 2-3 hours
- **Phase 3 (Testing):** 3-4 hours
- **Phase 4 (CI/CD):** 1-2 hours
- **Phase 5 (Documentation):** 2-3 hours
- **Phase 6 (Cleanup):** 30 minutes

**Total:** ~10-15 hours

---

## Future Considerations

After successful separation:

1. **Upstream Migration:** If Singularity and FilTools diverge, consider migrating to direct use of `ipld/go-car` and `ipfs/boxo`
2. **Release Cadence:** Establish independent release schedule
3. **Feature Development:** Add new tools without coordinating with Singularity
4. **Community:** Build separate community and contributor base
5. **Packaging:** Consider adding to package managers (brew, apt, etc.)
