# Testing Guide for NetDebug

This document describes how to test NetDebug comprehensively.

## Quick Start

### Prerequisites

Ensure you have Go 1.25.5 or later installed:

```bash
go version
# Should output: go version go1.25.5 or later
```

### Make Scripts Executable

```bash
chmod +x test-all.sh validate.sh
```

## Testing Options

### 1. Quick Validation (Pre-Commit)

Run fast checks before committing code:

```bash
./validate.sh
```

This performs:
- ✓ Go version check
- ✓ Code formatting check
- ✓ Import organization
- ✓ Static analysis (go vet)
- ✓ Dependency verification
- ✓ Quick build test
- ✓ Fast unit tests
- ✓ Common issues check

**Time:** ~30 seconds

### 2. Comprehensive Test Suite

Run all tests with full reporting:

```bash
./test-all.sh
```

This performs:
1. Go version verification
2. Dependency verification
3. go mod tidy
4. Code formatting check
5. Static analysis (go vet)
6. Full build test
7. Unit tests with race detection
8. Coverage analysis with HTML report
9. Integration tests

**Time:** 2-5 minutes

**Output Files:**
- `test-output.txt` - Unit test results
- `coverage.txt` - Coverage data
- `coverage.html` - Interactive coverage report
- `integration-output.txt` - Integration test results

### 3. Manual Testing Commands

#### Run All Tests

```bash
go test -v ./...
```

#### Run Tests with Race Detection

```bash
go test -v -race ./...
```

#### Run Tests with Coverage

```bash
go test -v -coverprofile=coverage.txt ./...
go tool cover -html=coverage.txt -o coverage.html
open coverage.html  # or xdg-open coverage.html on Linux
```

#### Run Specific Package Tests

```bash
# Test config package
go test -v ./internal/config/

# Test checks package
go test -v ./internal/checks/

# Test analyzer package
go test -v ./internal/analyzer/

# Test scheduler package
go test -v ./internal/scheduler/
```

#### Run Integration Tests Only

```bash
go test -v -tags=integration ./internal/scheduler/
```

#### Run Tests with Timeout

```bash
go test -v -timeout 30s ./...
```

#### Run Short Tests (Skip Long-Running)

```bash
go test -v -short ./...
```

## Understanding Test Output

### Passing Test

```
=== RUN   TestConfig_Validate
--- PASS: TestConfig_Validate (0.00s)
=== RUN   TestConfig_Load
--- PASS: TestConfig_Load (0.01s)
PASS
ok      github.com/ssohani/netdebug/internal/config     0.123s
```

### Failing Test

```
=== RUN   TestHTTPChecker_Check
    http_test.go:45: Check() error = <nil>, wantError true
--- FAIL: TestHTTPChecker_Check (0.05s)
FAIL
FAIL    github.com/ssohani/netdebug/internal/checks     0.234s
```

### Skipped Test

```
=== RUN   TestIntegration
    integration_test.go:15: Skipping integration test
--- SKIP: TestIntegration (0.00s)
```

### Race Condition Detected

```
WARNING: DATA RACE
Read at 0x00c000100000 by goroutine 7:
  github.com/ssohani/netdebug/internal/store.(*ResultStore).GetLatest()
      /path/to/store.go:45 +0x123

Previous write at 0x00c000100000 by goroutine 6:
  github.com/ssohani/netdebug/internal/store.(*ResultStore).Store()
      /path/to/store.go:32 +0x456
```

## Static Analysis

### Run go vet

```bash
go vet ./...
```

Checks for:
- Suspicious constructs
- Printf-like functions with incorrect format strings
- Unreachable code
- Incorrect struct tags
- And more...

### Check Code Formatting

```bash
# Check which files need formatting
gofmt -l .

# Format all files
gofmt -w .

# Check differences without modifying files
gofmt -d .
```

### Organize Imports (Optional)

```bash
# Install goimports
go install golang.org/x/tools/cmd/goimports@latest

# Check imports
goimports -l .

# Fix imports
goimports -w .
```

## Linting (Optional but Recommended)

### Install golangci-lint

```bash
# Binary install (recommended)
curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(go env GOPATH)/bin v1.55.2

# Or via go install
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
```

### Run Linter

```bash
golangci-lint run

# With all linters
golangci-lint run --enable-all

# Auto-fix issues
golangci-lint run --fix
```

## Continuous Integration

### GitHub Actions Example

Create `.github/workflows/test.yml`:

```yaml
name: Test

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
        with:
          go-version: '1.25.5'

      - name: Verify dependencies
        run: go mod verify

      - name: Build
        run: go build -v ./...

      - name: Run tests
        run: go test -v -race -coverprofile=coverage.txt ./...

      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          file: ./coverage.txt
```

## Benchmarking

### Run Benchmarks

```bash
# Run all benchmarks
go test -bench=. ./...

# Run specific benchmark
go test -bench=BenchmarkDNSChecker ./internal/checks/

# With memory stats
go test -bench=. -benchmem ./...

# Multiple iterations
go test -bench=. -benchtime=10s ./...
```

### Example Benchmark

Add to `*_test.go`:

```go
func BenchmarkDNSChecker_Check(b *testing.B) {
    checker := checks.NewDNSChecker(cfg, timeout)

    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        checker.Check(context.Background(), "example.com")
    }
}
```

## Performance Profiling

### CPU Profiling

```bash
go test -cpuprofile=cpu.prof -bench=. ./...
go tool pprof cpu.prof
```

### Memory Profiling

```bash
go test -memprofile=mem.prof -bench=. ./...
go tool pprof mem.prof
```

### Profiling Commands

Inside pprof:
```
(pprof) top10        # Show top 10 functions
(pprof) list funcName # Show source for function
(pprof) web          # Open in browser (requires graphviz)
```

## Testing Best Practices

### 1. Test Organization

```go
func TestFunctionName(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    string
        wantErr bool
    }{
        {"valid input", "test", "test", false},
        {"empty input", "", "", true},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Test logic
        })
    }
}
```

### 2. Use Table-Driven Tests

See `internal/config/config_test.go` for examples.

### 3. Mock External Dependencies

See `internal/checks/http_test.go` for httptest examples.

### 4. Test Edge Cases

- Nil inputs
- Empty strings
- Zero values
- Maximum values
- Timeout scenarios
- Concurrent access

### 5. Use Subtests

```go
t.Run("subtest name", func(t *testing.T) {
    // Subtest logic
})
```

## Debugging Failed Tests

### Verbose Output

```bash
go test -v ./path/to/package
```

### Run Single Test

```bash
go test -v -run TestFunctionName ./path/to/package
```

### Run Tests Matching Pattern

```bash
go test -v -run "TestDNS.*" ./...
```

### Print Debug Info

```go
t.Logf("Debug info: %v", variable)
```

### Stop on First Failure

```bash
go test -v -failfast ./...
```

## Coverage Goals

- **Overall:** Aim for 70%+ coverage
- **Critical paths:** 90%+ coverage
  - Configuration parsing
  - Error handling
  - Analysis engine
- **Nice to have:** 60%+ coverage
  - HTTP handlers
  - Helper functions

### Check Coverage by Package

```bash
go test -cover ./...
```

Output:
```
ok      github.com/ssohani/netdebug/internal/config     0.123s  coverage: 85.7% of statements
ok      github.com/ssohani/netdebug/internal/checks     0.234s  coverage: 72.3% of statements
ok      github.com/ssohani/netdebug/internal/analyzer   0.156s  coverage: 91.2% of statements
```

## Common Issues

### Tests Timeout

```bash
# Increase timeout
go test -timeout 60s ./...
```

### Race Detector Too Slow

```bash
# Run without race detector
go test -v ./...
```

### Tests Fail on CI But Pass Locally

- Check environment variables
- Check file paths (absolute vs relative)
- Check timezone differences
- Check network availability

### Import Cycle Errors

- Restructure packages
- Use interfaces to break cycles
- Move shared code to separate package

## Integration Testing

### Running Live Integration Tests

```bash
# Set environment variables
export TEST_TARGET_URL="http://example.com"

# Run integration tests
go test -v -tags=integration -timeout 60s ./internal/scheduler/
```

### Skipping Integration Tests

Integration tests are automatically skipped unless the `integration` build tag is specified.

## Summary Checklist

Before committing code:

- [ ] `./validate.sh` passes
- [ ] All tests pass: `go test ./...`
- [ ] Code is formatted: `gofmt -l .` returns nothing
- [ ] No vet warnings: `go vet ./...`
- [ ] Coverage is adequate: `go test -cover ./...`
- [ ] Build succeeds: `go build ./cmd/netdebug`

Before releasing:

- [ ] `./test-all.sh` passes completely
- [ ] Integration tests pass
- [ ] Performance benchmarks acceptable
- [ ] Memory leaks checked
- [ ] Race conditions checked
- [ ] Documentation updated

## Getting Help

If tests fail and you're unsure why:

1. Run with verbose output: `go test -v`
2. Check the specific test file for comments
3. Review test output carefully
4. Check for environment-specific issues
5. Consult the main README.md for requirements

For questions about the testing framework, see:
- https://pkg.go.dev/testing
- https://go.dev/doc/tutorial/add-a-test
