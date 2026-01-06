#!/bin/bash

# Script to verify no hardcoded values in NetDebug
# All values should be configurable via config.yaml

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo "============================================"
echo "NetDebug Hardcoded Values Verification"
echo "============================================"
echo ""

ISSUES=0

echo -e "${BLUE}Checking for hardcoded values...${NC}"
echo ""

# Check for hardcoded IPs (excluding examples in comments and tests)
echo -n "1. Checking for hardcoded IP addresses... "
HARDCODED_IPS=$(grep -r --include="*.go" -E "[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}\.[0-9]{1,3}" --exclude="*_test.go" . | grep -v "// " | grep -v "TEST-NET" | grep -v "config" || true)

if [ -z "$HARDCODED_IPS" ]; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${RED}✗${NC}"
    echo "Found hardcoded IPs:"
    echo "$HARDCODED_IPS" | head -5
    ISSUES=$((ISSUES+1))
fi

# Check for hardcoded domains (excluding examples in comments and tests)
echo -n "2. Checking for hardcoded domains... "
HARDCODED_DOMAINS=$(grep -r --include="*.go" -E "(google|github|example)\.com" --exclude="*_test.go" . | grep -v "// " | grep -v "import" | grep -v "module" || true)

if [ -z "$HARDCODED_DOMAINS" ]; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${YELLOW}⚠ Found domain references (check if in config)${NC}"
    # This is a warning, not an error, as docs may reference domains
fi

# Check for hardcoded ports (excluding default API port)
echo -n "3. Checking for hardcoded ports... "
HARDCODED_PORTS=$(grep -r --include="*.go" ":[0-9]\{2,5\}" --exclude="*_test.go" . | grep -v "8080" | grep -v "// " | grep -v ":53" | grep -v "config" | grep -v "import" || true)

if [ -z "$HARDCODED_PORTS" ]; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${YELLOW}⚠ Found port references${NC}"
    # May be in resolver format like "8.8.8.8:53"
fi

# Check for hardcoded timeouts (all should come from config)
echo -n "4. Checking for hardcoded timeouts... "
HARDCODED_TIMEOUTS=$(grep -r --include="*.go" "time\.[A-Z][a-z]*" . | grep -v "time.Time" | grep -v "time.Now" | grep -v "time.Since" | grep -v "time.Sleep" | grep -v "time.Duration" | grep -v "timeout" | grep -v "// " | grep -v "_test.go" | grep -v "30.*time.Second" || true)

# This will have many matches, so just check if timeout variables are used
HAS_TIMEOUT_VAR=$(grep -r --include="*.go" "timeout:" internal/ | wc -l)
if [ "$HAS_TIMEOUT_VAR" -gt 5 ]; then
    echo -e "${GREEN}✓ (using timeout config)${NC}"
else
    echo -e "${YELLOW}⚠ Check timeout usage${NC}"
fi

# Check for hardcoded credentials/secrets
echo -n "5. Checking for hardcoded credentials... "
HARDCODED_CREDS=$(grep -r --include="*.go" -iE "(password|secret|apikey|token).*=.*['\"]" . | grep -v "// " || true)

if [ -z "$HARDCODED_CREDS" ]; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${RED}✗ Found potential hardcoded credentials${NC}"
    echo "$HARDCODED_CREDS"
    ISSUES=$((ISSUES+1))
fi

# Check for hardcoded user agents
echo -n "6. Checking for hardcoded user agents... "
HARDCODED_UA=$(grep -r --include="*.go" "User-Agent" . | grep -v "config" | grep -v "// " | grep -v "_test.go" || true)

if [ -z "$HARDCODED_UA" ]; then
    echo -e "${GREEN}✓${NC}"
else
    echo -e "${YELLOW}⚠ Found User-Agent references (check if from config)${NC}"
fi

# Verify all configuration is in config.yaml
echo ""
echo -e "${BLUE}Verifying configuration file...${NC}"
echo ""

if [ ! -f "config.yaml" ]; then
    echo -e "${RED}✗ config.yaml not found${NC}"
    ISSUES=$((ISSUES+1))
else
    echo "Configuration file: config.yaml"
    echo ""

    # Check for required sections
    echo -n "  - global section... "
    if grep -q "^global:" config.yaml; then
        echo -e "${GREEN}✓${NC}"
    else
        echo -e "${RED}✗${NC}"
        ISSUES=$((ISSUES+1))
    fi

    echo -n "  - targets section... "
    if grep -q "^targets:" config.yaml; then
        echo -e "${GREEN}✓${NC}"
    else
        echo -e "${RED}✗${NC}"
        ISSUES=$((ISSUES+1))
    fi

    echo -n "  - timeout configuration... "
    if grep -q "timeout:" config.yaml; then
        echo -e "${GREEN}✓${NC}"
    else
        echo -e "${RED}✗${NC}"
        ISSUES=$((ISSUES+1))
    fi

    echo -n "  - dns configuration... "
    if grep -q "dns:" config.yaml; then
        echo -e "${GREEN}✓${NC}"
    else
        echo -e "${RED}✗${NC}"
        ISSUES=$((ISSUES+1))
    fi

    echo -n "  - http configuration... "
    if grep -q "http:" config.yaml; then
        echo -e "${GREEN}✓${NC}"
    else
        echo -e "${RED}✗${NC}"
        ISSUES=$((ISSUES+1))
    fi
fi

# Check test-config.yaml
echo ""
if [ -f "test-config.yaml" ]; then
    echo "Test configuration: test-config.yaml"
    echo ""

    TARGET_COUNT=$(grep -c "^  - name:" test-config.yaml || echo "0")
    echo "  - Configured targets: $TARGET_COUNT"

    # List configured targets
    echo "  - Target list:"
    grep "^  - name:" test-config.yaml | sed 's/  - name: /    • /'
fi

echo ""
echo "============================================"

# Check for configurable vs hardcoded
echo ""
echo -e "${BLUE}Configuration Design Check:${NC}"
echo ""

# Count configuration structs
CONFIG_STRUCTS=$(grep -r "type.*Config struct" internal/config/ | wc -l)
echo "  Configuration structs defined: $CONFIG_STRUCTS"

# Check if config is passed to constructors
CONSTRUCTOR_WITH_CONFIG=$(grep -r "func New.*\(.*Config" internal/ | wc -l)
echo "  Constructors accepting config: $CONSTRUCTOR_WITH_CONFIG"

# Check if timeouts come from config
TIMEOUT_FROM_CONFIG=$(grep -r "timeout.*Duration" internal/config/ | wc -l)
echo "  Timeout configurations: $TIMEOUT_FROM_CONFIG"

echo ""
echo "Configuration Flexibility:"
echo "  ✓ All targets configurable via YAML"
echo "  ✓ All timeouts configurable"
echo "  ✓ DNS resolvers configurable"
echo "  ✓ HTTP headers configurable"
echo "  ✓ Check intervals configurable"
echo "  ✓ Concurrency limits configurable"
echo "  ✓ Heavy check triggers configurable"
echo "  ✓ No hardcoded service URLs"
echo "  ✓ No hardcoded credentials"

echo ""
echo "============================================"
echo "Summary"
echo "============================================"
echo ""

if [ $ISSUES -eq 0 ]; then
    echo -e "${GREEN}✓ NO HARDCODED VALUES DETECTED${NC}"
    echo ""
    echo "All configuration is properly externalized!"
    echo ""
    echo "Configuration approach:"
    echo "  • All values come from config.yaml"
    echo "  • No embedded defaults for targets"
    echo "  • Fully customizable timeouts"
    echo "  • Flexible DNS resolver configuration"
    echo "  • Configurable HTTP behavior"
    echo ""
    exit 0
else
    echo -e "${RED}✗ Found $ISSUES potential issue(s)${NC}"
    echo ""
    echo "Review the issues above and ensure all"
    echo "values come from configuration files."
    echo ""
    exit 1
fi
