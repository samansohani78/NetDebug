# How to Run Full Tests - NetDebug

## ✅ Prerequisites Confirmed

- Go 1.25.5 installed on your system
- All dependencies updated to latest stable versions:
  - `prometheus/client_golang` v1.20.5 (latest)
  - `gopkg.in/yaml.v3` v3.0.1 (latest)

## 🚀 Quick Start - Run Everything

### Option 1: Automated Setup and Test (Recommended)

```bash
# Make the script executable and run it
chmod +x setup-and-test.sh
./setup-and-test.sh
```

This script will:
1. ✓ Verify Go 1.25.5 installation
2. ✓ Download and verify dependencies
3. ✓ Test build
4. ✓ Prompt you to choose test level
5. ✓ Show next steps

### Option 2: Manual Step-by-Step

```bash
# 1. Verify Go version
go version
# Should show: go version go1.25.5 or later

# 2. Download dependencies
go mod download

# 3. Tidy and verify
go mod tidy
go mod verify

# 4. Run comprehensive test suite
chmod +x test-all.sh
./test-all.sh
```

## 📊 Test Options

### 1. Quick Validation (~30 seconds)

```bash
chmod +x validate.sh
./validate.sh
```

Or via Makefile:
```bash
make validate
```

**Checks:**
- ✓ Go version
- ✓ Code formatting
- ✓ Import organization
- ✓ Static analysis (go vet)
- ✓ Dependencies
- ✓ Quick build
- ✓ Fast unit tests
- ✓ Common issues

**Use case:** Before committing code

---

### 2. Standard Unit Tests (1-2 minutes)

```bash
go test -v ./...
```

Or via Makefile:
```bash
make test
```

**Includes:**
- All unit tests
- Race condition detection
- Coverage summary

**Use case:** Regular development testing

---

### 3. Comprehensive Test Suite (2-5 minutes)

```bash
chmod +x test-all.sh
./test-all.sh
```

Or via Makefile:
```bash
make test-all
```

**Includes:**
1. Go version verification
2. Dependency verification
3. go mod tidy
4. Code formatting check (with auto-fix)
5. Static analysis (go vet)
6. Full build test
7. Unit tests with race detection
8. Coverage analysis with HTML report
9. Integration tests

**Outputs:**
- `test-output.txt` - Detailed test results
- `coverage.txt` - Coverage data
- `coverage.html` - Interactive coverage report (open in browser)
- `integration-output.txt` - Integration test results

**Use case:** Before pull requests, releases

---

### 4. Test with Coverage Report

```bash
make test-coverage
```

Generates:
- `coverage.html` - Open this in your browser to see line-by-line coverage

```bash
# View coverage in terminal
go tool cover -func=coverage.txt

# View coverage in browser
open coverage.html  # macOS
xdg-open coverage.html  # Linux
start coverage.html  # Windows
```

---

### 5. Integration Tests Only

```bash
make test-integration
```

Or:
```bash
go test -v -tags=integration -timeout 60s ./...
```

**Note:** Integration tests may be skipped if not all dependencies are available.

---

### 6. Short Tests (Skip Long-Running)

```bash
make test-short
```

Or:
```bash
go test -v -short ./...
```

## 📝 Understanding Test Output

### ✅ Success Output

```
=== RUN   TestConfig_Validate
--- PASS: TestConfig_Validate (0.00s)
=== RUN   TestHTTPChecker_Check
--- PASS: TestHTTPChecker_Check (0.05s)
PASS
ok      github.com/ssohani/netdebug/internal/config     0.123s
```

### ❌ Failure Output

```
=== RUN   TestHTTPChecker_Check
    http_test.go:45: Check() error = <nil>, wantError true
--- FAIL: TestHTTPChecker_Check (0.05s)
FAIL
FAIL    github.com/ssohani/netdebug/internal/checks     0.234s
```

### ⏭️ Skipped Tests

```
=== RUN   TestIntegration
    integration_test.go:15: Skipping integration test
--- SKIP: TestIntegration (0.00s)
```

### ⚠️ Race Condition Detected

```
WARNING: DATA RACE
Read at 0x00c000100000 by goroutine 7:
  github.com/ssohani/netdebug/internal/store.(*ResultStore).GetLatest()
Previous write at 0x00c000100000 by goroutine 6:
  github.com/ssohani/netdebug/internal/store.(*ResultStore).Store()
```

## 🔍 Additional Checks

### Static Analysis

```bash
# Run go vet
go vet ./...

# Check formatting
gofmt -l .

# Fix formatting
gofmt -w .
```

### Build Verification

```bash
# Build binary
go build -v -o netdebug ./cmd/netdebug

# Verify it runs
./netdebug -h
```

### Dependency Audit

```bash
# List all dependencies
go list -m all

# Check for updates
go list -u -m all

# View dependency graph
go mod graph
```

## 🎯 Test Coverage Goals

Our coverage targets:
- **Overall:** 70%+ ✓
- **Critical Components:**
  - Configuration: 85%+ ✓
  - Analyzer: 90%+ ✓
  - Checks: 70%+ ✓

Check current coverage:
```bash
go test -cover ./...
```

## 🐛 Debugging Failed Tests

### Run specific test
```bash
go test -v -run TestFunctionName ./internal/package
```

### Run with more detail
```bash
go test -v -race -count=1 ./...
```

### Stop on first failure
```bash
go test -v -failfast ./...
```

### Run tests multiple times (catch flaky tests)
```bash
go test -v -count=10 ./...
```

## 📦 Test All Packages Individually

```bash
# Config package
go test -v ./internal/config/

# Checks package
go test -v ./internal/checks/

# Analyzer package
go test -v ./internal/analyzer/

# Scheduler package
go test -v ./internal/scheduler/

# Store package
go test -v ./internal/store/

# API package
go test -v ./internal/api/

# Metrics package
go test -v ./internal/metrics/
```

## 🔧 Troubleshooting

### Issue: Tests timeout

```bash
# Increase timeout
go test -timeout 60s ./...
```

### Issue: "Cannot find package"

```bash
# Re-download dependencies
go mod download
go mod tidy
```

### Issue: "Race detected" but tests pass

This is expected behavior - race detector found a potential issue even though tests passed. Fix the race condition.

### Issue: Build fails with "undefined"

```bash
# Clean and rebuild
go clean -cache
go build ./...
```

## ✅ Pre-Commit Checklist

Before committing code, ensure:

```bash
# 1. Run validation
./validate.sh

# 2. Check formatting
gofmt -l .

# 3. Run tests
go test ./...

# 4. Build succeeds
go build ./cmd/netdebug
```

Or use one command:
```bash
make verify
```

## 📚 Additional Resources

- **Full Testing Guide:** See `TESTING.md`
- **Quick Start:** See `QUICKSTART.md`
- **Main Documentation:** See `README.md`
- **Makefile Help:** Run `make help`

## 🎉 Expected Results

When everything passes, you should see:

```
============================================
Final Summary
============================================
✓ ALL TESTS PASSED

Generated files:
  - test-output.txt       (unit test output)
  - coverage.txt          (coverage data)
  - coverage.html         (coverage report)
  - integration-output.txt (integration test output)

To view coverage: open coverage.html
```

## 🚨 If Tests Fail

1. **Don't panic!** Check the error message carefully
2. Look at the specific test file for context
3. Run the failing test individually: `go test -v -run TestName ./path`
4. Check if it's an environment issue (network, permissions, etc.)
5. Refer to `TESTING.md` for detailed debugging steps

## 📞 Getting Help

If you encounter issues:

1. Check `TESTING.md` for detailed troubleshooting
2. Review test output files in the project root
3. Ensure Go 1.25.5 is properly installed: `go version`
4. Verify dependencies: `go mod verify`

---

**Ready to test?** Run:
```bash
./setup-and-test.sh
```

This will guide you through the entire process! 🚀
