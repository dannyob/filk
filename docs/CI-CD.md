# CI/CD Documentation

This document describes the Continuous Integration and Continuous Deployment setup for the filk project.

## Overview

The project uses **GitHub Actions** for all CI/CD workflows. All workflows are located in `.github/workflows/`.

## Workflows

### 1. Tests (`test.yml`)

**Triggers:**
- Push to `main`, `develop`, or `feature/*` branches
- Pull requests to `main` or `develop`

**What it does:**
- Runs on Ubuntu with Go 1.23.x
- Verifies Go module dependencies
- Runs unit tests (`make test-unit`)
- Runs integration tests (`make test-integration`)
- Builds all three binaries
- Runs E2E tests (`make test-e2e`)
- Verifies binary help output

**Lint job:**
- Checks code formatting with `gofmt`
- Runs `go vet` for common issues
- Runs `golangci-lint` with configured linters (see `.golangci.yml`)

### 2. Build (`build.yml`)

**Triggers:**
- Push to `main` or `develop`
- Tags starting with `v*`
- Pull requests to `main` or `develop`

**What it does:**
- Builds binaries for multiple platforms:
  - Linux: AMD64, ARM64
  - macOS: AMD64, ARM64 (Apple Silicon)
  - Windows: AMD64
- Uploads build artifacts (retained for 7 days)

**Artifacts:**
Each platform produces:
- `filk-make-car`
- `filk-find-sp`
- `filk-make-deal`

### 3. Release (`release.yml`)

**Triggers:**
- Push of tags matching `v*` (e.g., `v0.1.0`)

**What it does:**
- Runs full test suite first
- Builds binaries for all platforms
- Creates compressed archives:
  - `.tar.gz` for Linux and macOS
  - `.zip` for Windows
- Creates GitHub Release with:
  - Release notes
  - All platform archives attached
  - Marks as prerelease if tag contains `rc`, `beta`, or `alpha`

**Creating a release:**
```bash
# Create and push a tag
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```

### 4. Coverage (`coverage.yml`)

**Triggers:**
- Push to `main` or `develop`
- Pull requests to `main` or `develop`

**What it does:**
- Generates code coverage report
- Uploads to Codecov (requires `CODECOV_TOKEN` secret)
- Adds coverage summary to GitHub Actions summary

**Setting up Codecov:**
1. Go to [codecov.io](https://codecov.io) and sign in with GitHub
2. Add the repository
3. Copy the upload token
4. Add as repository secret: Settings → Secrets → Actions → New secret
   - Name: `CODECOV_TOKEN`
   - Value: (paste token)

## Dependabot

**Configuration:** `.github/dependabot.yml`

Automatically creates PRs to:
- Update Go module dependencies (weekly)
- Update GitHub Actions versions (weekly)

PRs are labeled with `dependencies` and the ecosystem type.

## Code Quality

### golangci-lint

**Configuration:** `.golangci.yml`

Enabled linters:
- `errcheck` - Unchecked errors
- `gosimple` - Code simplification
- `govet` - Go vet checks
- `ineffassign` - Ineffectual assignments
- `staticcheck` - Advanced static analysis
- `unused` - Unused code detection
- `gofmt` - Code formatting
- `goimports` - Import organization
- `misspell` - Spelling errors
- `revive` - Fast linter with many rules
- `gosec` - Security issues

**Running locally:**
```bash
make lint
# or
golangci-lint run
```

## Branch Protection (Recommended)

For `main` branch, enable these protections in GitHub:

1. **Require pull request reviews**
   - At least 1 approval

2. **Require status checks to pass**
   - `Test` workflow
   - `Lint` workflow
   - `Build` workflow

3. **Require branches to be up to date**

4. **Include administrators**

## Secrets Configuration

Required secrets (Settings → Secrets → Actions):

| Secret | Required For | Description |
|--------|-------------|-------------|
| `CODECOV_TOKEN` | Coverage workflow | Upload coverage to Codecov |
| `GITHUB_TOKEN` | Release workflow | Automatically provided by GitHub |

## Local Testing

Before pushing, run the full test suite locally:

```bash
# Quick check
make test

# Full suite
make test-all

# With linting
make lint
make test-all

# Test coverage
make coverage
```

## Troubleshooting

### Build fails with dependency errors

```bash
# Clean and rebuild
make clean
go mod verify
go mod download
make build
```

### Lint fails locally but passes in CI

```bash
# Use same golangci-lint version as CI
golangci-lint --version
# Update if needed
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### E2E tests fail in CI but pass locally

- Check Go version matches (currently 1.23.x)
- Verify all test files have proper build tags
- Check for OS-specific assumptions in tests

## Maintenance

### Updating Go version

1. Update in all workflow files:
   - `.github/workflows/test.yml`
   - `.github/workflows/build.yml`
   - `.github/workflows/release.yml`
   - `.github/workflows/coverage.yml`

2. Update `go.mod`:
   ```bash
   go mod edit -go=1.24
   ```

3. Test locally before pushing

### Adding new linters

Edit `.golangci.yml`:
```yaml
linters:
  enable:
    - newlinter
```

Test locally:
```bash
golangci-lint run --disable-all --enable=newlinter
```
