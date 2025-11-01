# Contributing to filk

Thank you for your interest in contributing to filk!

## Development Setup

### Prerequisites

- Go 1.23.x or later
- Git
- Make

### Getting Started

1. Fork the repository
2. Clone your fork:
   ```bash
   git clone https://github.com/YOUR-USERNAME/filk
   cd filk
   ```

3. Add upstream remote:
   ```bash
   git remote add upstream https://github.com/dannyob/filk
   ```

4. Install dependencies:
   ```bash
   go mod download
   ```

5. Build and test:
   ```bash
   make build
   make test-all
   ```

## Development Workflow

### Creating a Branch

```bash
# Update your local main
git checkout main
git pull upstream main

# Create a feature branch
git checkout -b feature/your-feature-name
```

### Making Changes

1. Make your changes
2. Add tests for new functionality
3. Run tests and linting:
   ```bash
   make test-all
   make lint
   ```

4. Commit your changes:
   ```bash
   git add .
   git commit -m "feat: description of your changes"
   ```

### Commit Message Format

We follow conventional commits:

- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation changes
- `test:` - Test changes
- `refactor:` - Code refactoring
- `chore:` - Maintenance tasks

Examples:
```
feat: add support for custom storage provider filters
fix: correct piece size calculation in filk-make-car
docs: update installation instructions
test: add integration tests for deal creation
```

### Submitting a Pull Request

1. Push your branch to your fork:
   ```bash
   git push origin feature/your-feature-name
   ```

2. Open a Pull Request on GitHub
3. Fill out the PR template
4. Wait for CI checks to pass
5. Respond to review feedback

## Testing

### Test Structure

- **Unit tests** (`*_test.go`): Test individual functions/packages
- **Integration tests** (`test/integration/`): Test with real dependencies
- **E2E tests** (`test/e2e/`): Test complete workflows with built binaries

### Running Tests

```bash
# Unit tests only (fast)
make test-unit

# Integration tests
make test-integration

# E2E tests (builds binaries first)
make test-e2e

# All tests
make test-all

# With coverage
make coverage
```

### Writing Tests

#### Unit Tests
```go
package mypackage

import "testing"

func TestMyFunction(t *testing.T) {
    result := MyFunction("input")
    if result != "expected" {
        t.Errorf("expected 'expected', got '%s'", result)
    }
}
```

#### Integration Tests
```go
//go:build integration

package integration

import "testing"

func TestWithSingularity(t *testing.T) {
    if testing.Short() {
        t.Skip("skipping integration test in short mode")
    }
    // Test code here
}
```

#### E2E Tests
```go
//go:build e2e

package e2e

import "testing"

func TestBinaryExecution(t *testing.T) {
    cmd := exec.Command("../../bin/filk-make-car", "--help")
    // Test code here
}
```

## Code Style

### Go Style

- Follow standard Go conventions
- Use `gofmt` for formatting
- Run `golangci-lint` before committing

```bash
# Format code
make fmt

# Run linter
make lint
```

### Guidelines

1. **Keep functions small** - One function, one responsibility
2. **Write descriptive names** - Prefer `calculatePieceSize()` over `calc()`
3. **Add comments** - Especially for exported functions and complex logic
4. **Handle errors** - Never ignore errors; handle or propagate them
5. **Test your code** - Add tests for new functionality

### Code Review Checklist

Before submitting:

- [ ] Tests pass locally (`make test-all`)
- [ ] Linter passes (`make lint`)
- [ ] Code is formatted (`make fmt`)
- [ ] New code has tests
- [ ] Documentation is updated
- [ ] Commit messages follow convention

## Project Structure

```
filk/
├── cmd/                    # Command-line tools
│   ├── filk-make-car/     # CAR file creation
│   ├── filk-find-sp/      # Storage provider discovery
│   └── filk-make-deal/    # Deal creation
├── pkg/                    # Public libraries
│   ├── config/            # Configuration management
│   └── database/          # Database utilities
├── internal/              # Private utilities
│   └── testutil/          # Test helpers
├── test/                  # Test suites
│   ├── integration/       # Integration tests
│   └── e2e/              # End-to-end tests
├── docs/                  # Documentation
└── testdata/             # Test fixtures

```

## Documentation

### Code Documentation

- Add godoc comments to exported functions, types, and packages
- Use examples in godoc where helpful

```go
// CalculatePieceSize converts attoFIL per byte to FIL per GiB.
// It takes the price string from Lotus and the piece size in bytes.
//
// Example:
//   price := calculatePieceSize("1000000000", 1073741824)
//   fmt.Printf("Price: %.10f FIL/GiB", price)
func CalculatePieceSize(priceStr string, sizeBytes int64) float64 {
    // Implementation
}
```

### User Documentation

- Update README.md for user-facing changes
- Add examples to docs/ for complex features
- Update CLI help text when changing flags

## Getting Help

- Open an issue for bugs or feature requests
- Ask questions in discussions
- Check existing issues and PRs first

## License

By contributing, you agree that your contributions will be licensed under the same license as the project.

## Questions?

Feel free to open an issue with your question or reach out to the maintainers.

Thank you for contributing! 🚀
