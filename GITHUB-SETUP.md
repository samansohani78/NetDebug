# GitHub Setup Guide for NetDebug

## 🚀 Quick Push to GitHub

### Prerequisites

1. **Create the repository on GitHub** (if not already created):
   - Go to: https://github.com/new
   - Repository name: `NetDebug`
   - Description: "Production-ready Kubernetes network debugging and diagnostics service with DNS, TCP, HTTP checks, root cause analysis, and Prometheus metrics"
   - **Important:** Do NOT initialize with README, .gitignore, or license (we have these already)
   - Click "Create repository"

2. **Have your GitHub credentials ready**:
   - Username: `samansohani78` or `Saman Sohani`
   - Email: `saman@sohani.me`
   - Password OR Personal Access Token (if 2FA enabled)

---

## Option 1: Automated Script (Recommended)

```bash
cd /home/ssohani/Lab/my/repo/NetDebug

# Make script executable
chmod +x push-to-github.sh

# Run the script
./push-to-github.sh
```

**The script will:**
1. ✅ Configure Git user (Saman Sohani)
2. ✅ Initialize Git repository
3. ✅ Create/verify .gitignore
4. ✅ Stage all files
5. ✅ Create initial commit
6. ✅ Add remote origin
7. ✅ Push to GitHub

**Time:** 2-3 minutes (including credential entry)

---

## Option 2: Manual Steps

### Step 1: Configure Git

```bash
cd /home/ssohani/Lab/my/repo/NetDebug

git config user.name "Saman Sohani"
git config user.email "saman@sohani.me"
```

### Step 2: Initialize Repository (if needed)

```bash
# Check if already initialized
if [ ! -d .git ]; then
    git init
fi
```

### Step 3: Add Files

```bash
# Stage all files
git add .

# Check what will be committed
git status
```

### Step 4: Create Commit

```bash
git commit -m "Initial commit: NetDebug - Kubernetes Network Debugging Service

Features:
- DNS resolution with multiple resolvers
- TCP connectivity checks
- HTTP/HTTPS requests with TLS validation
- Root cause analysis with intelligent heuristics
- Prometheus metrics export
- REST API for inspection
- Structured JSON logging
- Complete YAML configuration (no hardcoded values)

Testing:
- Unit tests (70%+ coverage)
- Functional tests with real targets (google.com, iran.gov.ir)

Deployment:
- Kubernetes manifests (Deployment/DaemonSet)
- Docker multi-stage build
- Production-ready

Technology:
- Go 1.25.5
- Prometheus client v1.20.5

🤖 Generated with Claude Code"
```

### Step 5: Add Remote

```bash
git remote add origin https://github.com/samansohani78/NetDebug.git
```

### Step 6: Push to GitHub

```bash
# Push to main branch
git branch -M main
git push -u origin main
```

**You'll be prompted for credentials:**
- Username: `samansohani78`
- Password: Your GitHub password OR Personal Access Token

---

## Option 3: Using SSH (Recommended for 2FA)

### Step 1: Set up SSH key (if not already)

```bash
# Generate SSH key
ssh-keygen -t ed25519 -C "saman@sohani.me"

# Start SSH agent
eval "$(ssh-agent -s)"

# Add key
ssh-add ~/.ssh/id_ed25519

# Copy public key
cat ~/.ssh/id_ed25519.pub
```

### Step 2: Add SSH key to GitHub

1. Go to: https://github.com/settings/ssh/new
2. Title: "NetDebug Development"
3. Paste the public key from above
4. Click "Add SSH key"

### Step 3: Push using SSH

```bash
cd /home/ssohani/Lab/my/repo/NetDebug

# Configure git
git config user.name "Saman Sohani"
git config user.email "saman@sohani.me"

# Initialize if needed
git init

# Add files
git add .

# Commit
git commit -m "Initial commit: NetDebug - Kubernetes Network Debugging Service"

# Add remote (SSH)
git remote add origin git@github.com:samansohani78/NetDebug.git

# Push
git branch -M main
git push -u origin main
```

---

## Personal Access Token (for HTTPS with 2FA)

If you have 2FA enabled, you need a Personal Access Token:

### Create Token

1. Go to: https://github.com/settings/tokens
2. Click "Generate new token (classic)"
3. Note: "NetDebug Development"
4. Expiration: 90 days (or custom)
5. Select scopes:
   - ✅ `repo` (all sub-scopes)
6. Click "Generate token"
7. **Copy the token** (you won't see it again!)

### Use Token

When prompted for password, use the token instead:

```
Username: samansohani78
Password: [paste your token here]
```

---

## Verify Push

After pushing, verify:

```bash
# Check remote
git remote -v

# Should show:
# origin  https://github.com/samansohani78/NetDebug.git (fetch)
# origin  https://github.com/samansohani78/NetDebug.git (push)

# Check branch
git branch -a

# Should show:
# * main
#   remotes/origin/main
```

Visit: https://github.com/samansohani78/NetDebug

You should see:
- ✅ All files uploaded
- ✅ README.md displayed
- ✅ ~40 files in repository
- ✅ Commit message visible

---

## Troubleshooting

### Issue: "repository not found"

**Solution:** Create the repository first at https://github.com/new

### Issue: "authentication failed"

**Solution:** Use Personal Access Token instead of password

### Issue: "remote origin already exists"

**Solution:**
```bash
git remote set-url origin https://github.com/samansohani78/NetDebug.git
```

### Issue: "refusing to merge unrelated histories"

**Solution:**
```bash
git pull origin main --allow-unrelated-histories
# Resolve any conflicts
git push -u origin main
```

### Issue: Push is rejected

**Solution:**
```bash
# Force push (if repository is empty and it's safe)
git push -u origin main --force

# Or pull first
git pull origin main --rebase
git push -u origin main
```

---

## After Successful Push

### 1. Add Repository Details

On GitHub:
1. Go to https://github.com/samansohani78/NetDebug
2. Click "About" (gear icon)
3. Add:
   - Description: "Production-ready Kubernetes network debugging service"
   - Website: (if you have one)
   - Topics: `kubernetes`, `monitoring`, `networking`, `diagnostics`, `go`, `prometheus`, `observability`, `devops`, `sre`

### 2. Enable Features (Optional)

- ✅ Issues (for bug tracking)
- ✅ Wiki (for additional docs)
- ⬜ Projects (if needed)
- ⬜ Discussions (for community)

### 3. Add Branch Protection (Optional)

Settings → Branches → Add rule:
- Branch name pattern: `main`
- ✅ Require pull request before merging
- ✅ Require status checks to pass

### 4. Set up GitHub Actions (Optional)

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
          go-version: '1.25'
      - run: go test -v ./...
```

### 5. Add Badges to README (Optional)

Add to top of README.md:

```markdown
[![Go Report Card](https://goreportcard.com/badge/github.com/samansohani78/NetDebug)](https://goreportcard.com/report/github.com/samansohani78/NetDebug)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
```

---

## Clone Command for Others

Once pushed, others can clone:

```bash
git clone https://github.com/samansohani78/NetDebug.git
cd NetDebug
go mod download
make build
```

---

## Repository Structure

After push, your GitHub repo will have:

```
NetDebug/
├── README.md (main documentation)
├── LICENSE (if you add one)
├── go.mod (Go 1.25.5)
├── go.sum (dependencies)
├── cmd/netdebug/main.go
├── internal/* (all internal packages)
├── pkg/model/types.go
├── manifests/* (Kubernetes)
├── Dockerfile
├── Makefile
├── config.yaml
├── test-config.yaml
├── All test scripts
├── All documentation (13 MD files)
└── .gitignore
```

**Total:** ~40 files, ~6000 lines of code + docs

---

## Summary Commands

```bash
# Automated (easiest)
./push-to-github.sh

# Manual HTTPS
git init
git add .
git commit -m "Initial commit"
git remote add origin https://github.com/samansohani78/NetDebug.git
git push -u origin main

# Manual SSH
git init
git add .
git commit -m "Initial commit"
git remote add origin git@github.com:samansohani78/NetDebug.git
git push -u origin main
```

---

## Ready to Push?

```bash
cd /home/ssohani/Lab/my/repo/NetDebug
chmod +x push-to-github.sh
./push-to-github.sh
```

The script will guide you through everything! 🚀
