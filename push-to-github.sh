#!/bin/bash

# Script to push NetDebug to GitHub
# Repository: https://github.com/samansohani78/NetDebug

set -e

RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

echo "============================================"
echo "Push NetDebug to GitHub"
echo "============================================"
echo ""
echo "Repository: https://github.com/samansohani78/NetDebug"
echo "User: Saman Sohani"
echo "Email: saman@sohani.me"
echo ""
echo "============================================"
echo ""

# Check if git is installed
if ! command -v git &> /dev/null; then
    echo -e "${RED}✗ Git is not installed${NC}"
    echo "Install git first: sudo apt-get install git"
    exit 1
fi

echo -e "${BLUE}[1/7] Configuring Git user...${NC}"
git config user.name "Saman Sohani"
git config user.email "saman@sohani.me"
echo -e "${GREEN}✓ Git user configured${NC}"
echo "  Name: $(git config user.name)"
echo "  Email: $(git config user.email)"
echo ""

# Check if already a git repository
if [ -d .git ]; then
    echo -e "${BLUE}[2/7] Git repository already initialized${NC}"
    echo -e "${GREEN}✓ Using existing repository${NC}"
else
    echo -e "${BLUE}[2/7] Initializing Git repository...${NC}"
    git init
    echo -e "${GREEN}✓ Git repository initialized${NC}"
fi
echo ""

echo -e "${BLUE}[3/7] Creating .gitignore (if needed)...${NC}"
if [ -f .gitignore ]; then
    echo -e "${GREEN}✓ .gitignore already exists${NC}"
else
    cat > .gitignore <<'EOF'
# Binaries
netdebug
netdebug-test
*.exe
*.dll
*.so
*.dylib

# Test outputs
*.test
*.out
coverage.txt
coverage.html
test-output.txt
coverage-output.txt
integration-output.txt
functional-test.log
vet-output.txt
build-output.txt

# Vendor
vendor/

# IDE
.idea/
.vscode/
*.swp
*.swo
*~

# OS
.DS_Store
Thumbs.db

# Temporary
tmp/
temp/
*.tmp
*.log

# Build artifacts
dist/
build/
EOF
    echo -e "${GREEN}✓ .gitignore created${NC}"
fi
echo ""

echo -e "${BLUE}[4/7] Staging files...${NC}"
git add .
echo -e "${GREEN}✓ Files staged${NC}"

# Show what will be committed
echo ""
echo "Files to be committed:"
git status --short | head -20
FILE_COUNT=$(git status --short | wc -l)
echo "... and $FILE_COUNT files total"
echo ""

echo -e "${BLUE}[5/7] Creating commit...${NC}"

# Check if there are any changes to commit
if git diff --cached --quiet; then
    echo -e "${YELLOW}⚠ No changes to commit${NC}"
    echo "All files already committed."
else
    git commit -m "Initial commit: NetDebug - Kubernetes Network Debugging Service

Features:
- DNS resolution with multiple resolvers (default, explicit, fallback)
- TCP connectivity checks with error classification
- HTTP/HTTPS requests with TLS validation
- Root cause analysis with intelligent heuristics
- Prometheus metrics export
- REST API for inspection
- Event-driven heavy diagnostics (traceroute/mtr)
- Structured JSON logging
- Complete configuration via YAML (no hardcoded values)

Testing:
- Unit tests (70%+ coverage)
- Integration tests
- Functional tests with real targets (google.com, iran.gov.ir)
- Configuration validation

Deployment:
- Kubernetes Deployment manifest
- Kubernetes DaemonSet manifest
- Docker multi-stage build
- Non-root container (UID 10001)
- Production-ready

Technology:
- Go 1.25.5
- Prometheus client v1.20.5
- YAML configuration
- Alpine Linux container

Documentation:
- Complete README with architecture diagrams
- Functional test guide with real examples
- Quick start guide
- Testing documentation
- Example outputs and metrics

🤖 Generated with Claude Code
Co-Authored-By: Claude Sonnet 4.5 <noreply@anthropic.com>"

    echo -e "${GREEN}✓ Commit created${NC}"
fi
echo ""

echo -e "${BLUE}[6/7] Adding remote repository...${NC}"

# Check if remote already exists
if git remote | grep -q "^origin$"; then
    CURRENT_REMOTE=$(git remote get-url origin)
    echo "Remote 'origin' already exists: $CURRENT_REMOTE"

    if [ "$CURRENT_REMOTE" != "https://github.com/samansohani78/NetDebug.git" ]; then
        echo "Updating remote URL..."
        git remote set-url origin https://github.com/samansohani78/NetDebug.git
        echo -e "${GREEN}✓ Remote URL updated${NC}"
    else
        echo -e "${GREEN}✓ Remote already configured correctly${NC}"
    fi
else
    git remote add origin https://github.com/samansohani78/NetDebug.git
    echo -e "${GREEN}✓ Remote added${NC}"
fi
echo ""

echo -e "${BLUE}[7/7] Pushing to GitHub...${NC}"
echo ""
echo -e "${YELLOW}NOTE: You will be prompted for your GitHub credentials.${NC}"
echo ""
echo "If you have 2FA enabled, you'll need to use a Personal Access Token:"
echo "  1. Go to: https://github.com/settings/tokens"
echo "  2. Generate new token (classic)"
echo "  3. Select scopes: repo (all)"
echo "  4. Use the token as your password"
echo ""
echo "Alternatively, use SSH:"
echo "  git remote set-url origin git@github.com:samansohani78/NetDebug.git"
echo ""
read -p "Press Enter to continue with push..."
echo ""

# Check current branch
CURRENT_BRANCH=$(git branch --show-current)
if [ -z "$CURRENT_BRANCH" ]; then
    CURRENT_BRANCH="main"
    git branch -M main
fi

echo "Pushing branch: $CURRENT_BRANCH"
echo ""

# Push to GitHub
if git push -u origin $CURRENT_BRANCH; then
    echo ""
    echo -e "${GREEN}✓ Successfully pushed to GitHub!${NC}"
    echo ""
    echo "============================================"
    echo "Success!"
    echo "============================================"
    echo ""
    echo "Repository URL:"
    echo "  https://github.com/samansohani78/NetDebug"
    echo ""
    echo "Next steps:"
    echo "  1. View your repository: https://github.com/samansohani78/NetDebug"
    echo "  2. Add a description and topics"
    echo "  3. Enable GitHub Actions (optional)"
    echo "  4. Set up branch protection (optional)"
    echo ""
    echo "Clone command for others:"
    echo "  git clone https://github.com/samansohani78/NetDebug.git"
    echo ""
else
    echo ""
    echo -e "${RED}✗ Push failed${NC}"
    echo ""
    echo "Common solutions:"
    echo ""
    echo "1. If authentication failed:"
    echo "   - Use Personal Access Token instead of password"
    echo "   - Generate at: https://github.com/settings/tokens"
    echo ""
    echo "2. If repository doesn't exist:"
    echo "   - Create it at: https://github.com/new"
    echo "   - Name: NetDebug"
    echo "   - Don't initialize with README (we have one)"
    echo ""
    echo "3. Use SSH instead:"
    echo "   git remote set-url origin git@github.com:samansohani78/NetDebug.git"
    echo "   git push -u origin $CURRENT_BRANCH"
    echo ""
    exit 1
fi
