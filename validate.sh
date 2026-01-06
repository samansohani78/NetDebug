#!/bin/bash

# Quick validation script for NetDebug
# Runs fast checks before committing

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo "NetDebug Quick Validation"
echo "========================="
echo ""

ERRORS=0

# Check Go version
echo -n "Go version check... "
if command -v go &> /dev/null; then
    GO_VERSION=$(go version | awk '{print $3}')
    echo -e "${GREEN}✓${NC} ($GO_VERSION)"
else
    echo -e "${RED}✗ Go not found${NC}"
    ERRORS=$((ERRORS+1))
fi

# Check formatting
echo -n "Code formatting... "
UNFORMATTED=$(gofmt -l . 2>/dev/null || echo "")
if [ -z "$UNFORMATTED" ]; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${YELLOW}⚠${NC}"
    echo "  Files need formatting:"
    echo "$UNFORMATTED" | sed 's/^/    /'
    echo "  Run: gofmt -w ."
    ERRORS=$((ERRORS+1))
fi

# Check imports
echo -n "Import organization... "
if command -v goimports &> /dev/null; then
    UNORGANIZED=$(goimports -l . 2>/dev/null || echo "")
    if [ -z "$UNORGANIZED" ]; then
        echo -e "${GREEN}✓${NC}"
    else
        echo -e "${YELLOW}⚠${NC}"
        echo "  Run: goimports -w ."
    fi
else
    echo -e "${YELLOW}⚠ goimports not installed${NC}"
    echo "  Install: go install golang.org/x/tools/cmd/goimports@latest"
fi

# Check for common issues
echo -n "Static analysis (go vet)... "
if go vet ./... > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${RED}✗${NC}"
    echo "  Run: go vet ./..."
    ERRORS=$((ERRORS+1))
fi

# Check dependencies
echo -n "Dependencies... "
if go mod verify > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${RED}✗${NC}"
    echo "  Run: go mod tidy"
    ERRORS=$((ERRORS+1))
fi

# Quick build test
echo -n "Build test... "
if go build -o /tmp/netdebug-test ./cmd/netdebug > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC}"
    rm -f /tmp/netdebug-test
else
    echo -e "${RED}✗${NC}"
    ERRORS=$((ERRORS+1))
fi

# Quick test run (without race detector for speed)
echo -n "Unit tests... "
if go test -short ./... > /dev/null 2>&1; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${RED}✗${NC}"
    echo "  Run: go test ./..."
    ERRORS=$((ERRORS+1))
fi

# Check for common mistakes
echo -n "Common issues check... "
ISSUES=0

# Check for TODO/FIXME comments
TODOS=$(grep -r "TODO\|FIXME" --include="*.go" . 2>/dev/null | wc -l || echo "0")
if [ "$TODOS" -gt 0 ]; then
    echo -e "${YELLOW}⚠${NC}"
    echo "  Found $TODOS TODO/FIXME comments"
else
    echo -e "${GREEN}✓${NC}"
fi

# Check for fmt.Println in non-test files
PRINTLNS=$(grep -r "fmt.Println" --include="*.go" --exclude="*_test.go" . 2>/dev/null | wc -l || echo "0")
if [ "$PRINTLNS" -gt 0 ]; then
    echo -n "  "
    echo -e "${YELLOW}⚠ Found $PRINTLNS fmt.Println calls (use log package instead)${NC}"
fi

# Check for hardcoded credentials
SECRETS=$(grep -rE "password|secret|token|key" --include="*.go" . 2>/dev/null | grep -v "// " | grep -v "config" | wc -l || echo "0")
if [ "$SECRETS" -gt 5 ]; then
    echo -n "  "
    echo -e "${YELLOW}⚠ Found potential hardcoded credentials${NC}"
fi

echo ""
echo "========================="
if [ $ERRORS -eq 0 ]; then
    echo -e "${GREEN}✓ All checks passed!${NC}"
    echo ""
    echo "Ready to commit."
    exit 0
else
    echo -e "${RED}✗ Found $ERRORS error(s)${NC}"
    echo ""
    echo "Please fix the issues before committing."
    exit 1
fi
