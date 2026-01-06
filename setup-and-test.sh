#!/bin/bash

# Setup and Test Script for NetDebug
# This script prepares the environment and runs all tests

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

echo "============================================"
echo "NetDebug - Setup and Test"
echo "============================================"
echo ""

# Step 1: Check Go version
echo -e "${CYAN}Step 1: Checking Go installation...${NC}"
if ! command -v go &> /dev/null; then
    echo -e "${RED}✗ Go is not installed${NC}"
    echo ""
    echo "Please install Go 1.25.5 or later from: https://go.dev/dl/"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}')
echo -e "${GREEN}✓ Go installed: $GO_VERSION${NC}"

# Check if version is at least 1.25
GO_MAJOR=$(echo $GO_VERSION | sed 's/go//' | cut -d. -f1)
GO_MINOR=$(echo $GO_VERSION | sed 's/go//' | cut -d. -f2)

if [ "$GO_MAJOR" -lt 1 ] || ([ "$GO_MAJOR" -eq 1 ] && [ "$GO_MINOR" -lt 25 ]); then
    echo -e "${YELLOW}⚠ Warning: Go 1.25.5 or later is recommended${NC}"
    echo "Current version: $GO_VERSION"
    echo ""
fi

echo ""

# Step 2: Make scripts executable
echo -e "${CYAN}Step 2: Making scripts executable...${NC}"
chmod +x test-all.sh validate.sh 2>/dev/null || true
echo -e "${GREEN}✓ Scripts are executable${NC}"
echo ""

# Step 3: Verify and download dependencies
echo -e "${CYAN}Step 3: Setting up dependencies...${NC}"
echo "Running: go mod download"
go mod download

echo "Running: go mod tidy"
go mod tidy

echo "Running: go mod verify"
go mod verify

echo -e "${GREEN}✓ Dependencies ready${NC}"
echo ""

# Step 4: Display dependency information
echo -e "${CYAN}Step 4: Dependency information...${NC}"
echo ""
echo "Direct dependencies:"
go list -m -f '{{if not .Indirect}}{{.Path}}@{{.Version}}{{end}}' all | grep -v "^$"
echo ""
echo "Total dependencies:"
go list -m all | wc -l
echo ""

# Step 5: Quick build test
echo -e "${CYAN}Step 5: Testing build...${NC}"
echo "Building NetDebug..."
if go build -v -o netdebug-test ./cmd/netdebug; then
    echo -e "${GREEN}✓ Build successful${NC}"
    rm -f netdebug-test
else
    echo -e "${RED}✗ Build failed${NC}"
    exit 1
fi
echo ""

# Step 6: Ask user which test to run
echo -e "${CYAN}Step 6: Choose test option...${NC}"
echo ""
echo "Available test options:"
echo "  1) Quick validation (30 seconds)"
echo "  2) Unit tests only (1-2 minutes)"
echo "  3) Comprehensive test suite (2-5 minutes)"
echo "  4) Skip testing for now"
echo ""
read -p "Select option [1-4]: " -n 1 -r
echo
echo ""

case $REPLY in
    1)
        echo -e "${BLUE}Running quick validation...${NC}"
        echo ""
        ./validate.sh
        ;;
    2)
        echo -e "${BLUE}Running unit tests...${NC}"
        echo ""
        go test -v -race ./...
        ;;
    3)
        echo -e "${BLUE}Running comprehensive test suite...${NC}"
        echo ""
        ./test-all.sh
        ;;
    4)
        echo -e "${YELLOW}Skipping tests${NC}"
        ;;
    *)
        echo -e "${YELLOW}Invalid option, skipping tests${NC}"
        ;;
esac

echo ""
echo "============================================"
echo "Setup Complete!"
echo "============================================"
echo ""
echo "Next steps:"
echo ""
echo "1. Run tests:"
echo "   make test              # Quick tests"
echo "   make test-all          # Comprehensive suite"
echo "   make validate          # Pre-commit checks"
echo ""
echo "2. Build and run:"
echo "   make build             # Build binary"
echo "   make run               # Build and run with config.yaml"
echo ""
echo "3. Docker:"
echo "   make docker-build      # Build Docker image"
echo ""
echo "4. Kubernetes:"
echo "   make k8s-deploy        # Deploy to Kubernetes"
echo ""
echo "5. Documentation:"
echo "   cat README.md          # Full documentation"
echo "   cat QUICKSTART.md      # Quick start guide"
echo "   cat TESTING.md         # Testing guide"
echo ""
echo -e "${GREEN}Happy debugging! 🚀${NC}"
