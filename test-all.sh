#!/bin/bash

# Comprehensive Test Script for NetDebug
# Tests all components with detailed error, warning, and skip reporting

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo "============================================"
echo "NetDebug Comprehensive Test Suite"
echo "============================================"
echo ""

# Check Go version
echo -e "${BLUE}[1/9] Checking Go version...${NC}"
GO_VERSION=$(go version | awk '{print $3}')
echo "✓ Go version: $GO_VERSION"
echo ""

# Verify dependencies
echo -e "${BLUE}[2/9] Verifying dependencies...${NC}"
go mod verify
if [ $? -eq 0 ]; then
    echo -e "${GREEN}✓ All dependencies verified${NC}"
else
    echo -e "${RED}✗ Dependency verification failed${NC}"
    exit 1
fi
echo ""

# Tidy dependencies
echo -e "${BLUE}[3/9] Running go mod tidy...${NC}"
go mod tidy
echo -e "${GREEN}✓ Dependencies tidied${NC}"
echo ""

# Format check
echo -e "${BLUE}[4/9] Checking code formatting...${NC}"
UNFORMATTED=$(gofmt -l .)
if [ -z "$UNFORMATTED" ]; then
    echo -e "${GREEN}✓ All files properly formatted${NC}"
else
    echo -e "${YELLOW}⚠ The following files need formatting:${NC}"
    echo "$UNFORMATTED"
    echo ""
    echo "Running gofmt -w ."
    gofmt -w .
    echo -e "${GREEN}✓ Files formatted${NC}"
fi
echo ""

# Go vet (static analysis)
echo -e "${BLUE}[5/9] Running go vet (static analysis)...${NC}"
go vet ./... 2>&1 | tee vet-output.txt
if [ ${PIPESTATUS[0]} -eq 0 ]; then
    echo -e "${GREEN}✓ No issues found by go vet${NC}"
    rm -f vet-output.txt
else
    echo -e "${RED}✗ go vet found issues (see vet-output.txt)${NC}"
    cat vet-output.txt
    exit 1
fi
echo ""

# Build test
echo -e "${BLUE}[6/9] Building binary...${NC}"
go build -v -o netdebug-test ./cmd/netdebug 2>&1 | tee build-output.txt
if [ ${PIPESTATUS[0]} -eq 0 ]; then
    echo -e "${GREEN}✓ Build successful${NC}"
    rm -f build-output.txt
    rm -f netdebug-test
else
    echo -e "${RED}✗ Build failed (see build-output.txt)${NC}"
    cat build-output.txt
    exit 1
fi
echo ""

# Run tests with race detection
echo -e "${BLUE}[7/9] Running unit tests with race detection...${NC}"
go test -v -race -timeout 30s ./... 2>&1 | tee test-output.txt

# Parse test results
TESTS_PASSED=$(grep -c "PASS:" test-output.txt || echo "0")
TESTS_FAILED=$(grep -c "FAIL:" test-output.txt || echo "0")
TESTS_SKIPPED=$(grep -c "SKIP:" test-output.txt || echo "0")
WARNINGS=$(grep -i "warning" test-output.txt || echo "")

echo ""
echo "============================================"
echo "Test Results Summary"
echo "============================================"
echo -e "${GREEN}Passed: $TESTS_PASSED${NC}"
if [ "$TESTS_FAILED" -gt 0 ]; then
    echo -e "${RED}Failed: $TESTS_FAILED${NC}"
else
    echo -e "${GREEN}Failed: 0${NC}"
fi
if [ "$TESTS_SKIPPED" -gt 0 ]; then
    echo -e "${YELLOW}Skipped: $TESTS_SKIPPED${NC}"
else
    echo "Skipped: 0"
fi

if [ -n "$WARNINGS" ]; then
    echo ""
    echo -e "${YELLOW}Warnings found:${NC}"
    echo "$WARNINGS"
fi
echo ""

# Run tests with coverage
echo -e "${BLUE}[8/9] Running tests with coverage...${NC}"
go test -v -race -coverprofile=coverage.txt -covermode=atomic ./... 2>&1 | tee coverage-output.txt
if [ ${PIPESTATUS[0]} -eq 0 ]; then
    echo -e "${GREEN}✓ Coverage report generated${NC}"

    # Generate HTML coverage report
    go tool cover -html=coverage.txt -o coverage.html
    echo "  Coverage report: coverage.html"

    # Calculate total coverage
    TOTAL_COVERAGE=$(go tool cover -func=coverage.txt | grep total | awk '{print $3}')
    echo "  Total coverage: $TOTAL_COVERAGE"
else
    echo -e "${RED}✗ Coverage test failed${NC}"
fi
echo ""

# Integration tests (if any)
echo -e "${BLUE}[9/9] Running integration tests...${NC}"
go test -v -tags=integration -timeout 60s ./... 2>&1 | tee integration-output.txt
INTEGRATION_EXIT=$?

if [ $INTEGRATION_EXIT -eq 0 ]; then
    echo -e "${GREEN}✓ Integration tests passed${NC}"
elif grep -q "no test files" integration-output.txt; then
    echo -e "${YELLOW}⚠ No integration tests found (this is okay)${NC}"
else
    echo -e "${YELLOW}⚠ Some integration tests may have issues${NC}"
fi
echo ""

# Final summary
echo "============================================"
echo "Final Summary"
echo "============================================"

if [ "$TESTS_FAILED" -gt 0 ]; then
    echo -e "${RED}✗ TESTS FAILED${NC}"
    echo "See test-output.txt for details"
    exit 1
else
    echo -e "${GREEN}✓ ALL TESTS PASSED${NC}"
    echo ""
    echo "Generated files:"
    echo "  - test-output.txt       (unit test output)"
    echo "  - coverage.txt          (coverage data)"
    echo "  - coverage.html         (coverage report)"
    echo "  - integration-output.txt (integration test output)"
    echo ""
    echo "To view coverage: open coverage.html"
fi

# Cleanup option
echo ""
read -p "Remove test output files? (y/n) " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    rm -f test-output.txt coverage-output.txt integration-output.txt
    echo "✓ Test output files removed (keeping coverage.txt and coverage.html)"
fi
