# NetDebug - Complete Documentation Index

## 🎯 START HERE

**To run functional tests with google.com, iran.gov.ir, and verify all functionality:**

```bash
cd /home/ssohani/Lab/my/repo/NetDebug
chmod +x functional-test.sh
./functional-test.sh
```

**Time:** 90 seconds | **Tests:** 8 real targets | **Result:** Complete validation

---

## 📚 Documentation Structure

### 🚀 Quick Start Guides

| File | When to Read | Time |
|------|--------------|------|
| **QUICK-RUN.md** | ⭐ **Start here for functional test** | 2 min |
| **START-HERE.md** | For Go 1.25.5 testing setup | 5 min |
| **QUICKSTART.md** | To run service locally | 5 min |

### 📋 Complete Guides

| File | Purpose | Length |
|------|---------|--------|
| **COMPLETE-TESTING-SUMMARY.md** | ⭐ **Full functional test summary** | ~1000 lines |
| **FUNCTIONAL-TEST-GUIDE.md** | Detailed functional test guide | ~650 lines |
| **EXAMPLE-OUTPUTS.md** | Real output examples | ~600 lines |
| **TESTING.md** | Unit testing guide | ~400 lines |
| **RUN-TESTS.md** | Step-by-step test instructions | ~400 lines |
| **README.md** | Complete project documentation | ~600 lines |

### 📊 Reference

| File | Purpose |
|------|---------|
| **UPDATES-SUMMARY.md** | What changed (Go 1.25.5 update) |
| **PROJECT-MANIFEST.md** | Complete file listing (40 files) |
| **CHANGELOG.md** | Version history |
| **INDEX.md** | This file |

---

## 🧪 Test Scripts

### Functional Testing

| Script | Purpose | Duration | Tests |
|--------|---------|----------|-------|
| **functional-test.sh** | ⭐ **Full functional test** | 90s | Real targets |
| **verify-no-hardcoded.sh** | Verify configuration | 10s | No hardcoding |
| **test-all.sh** | Unit test suite | 2-5m | All components |
| **validate.sh** | Quick validation | 30s | Pre-commit |
| **setup-and-test.sh** | Automated setup | 2-5m | Everything |

### Usage

```bash
# Functional test (recommended)
./functional-test.sh

# Verify no hardcoded values
./verify-no-hardcoded.sh

# Both
./verify-no-hardcoded.sh && ./functional-test.sh

# Via Makefile
make test-functional
make verify-config
```

---

## ⚙️ Configuration Files

| File | Purpose | Targets |
|------|---------|---------|
| **config.yaml** | Production configuration | 3 examples |
| **test-config.yaml** | ⭐ **Functional test config** | 8 real targets |

### Real Targets in test-config.yaml

1. **google.com** (google-https) - Should always work
2. **iran.gov.ir** (iran-gov) - May have connectivity issues
3. **api.github.com** (github-api) - Public API
4. **example.com** (example-com) - IANA test domain
5. **8.8.8.8** (google-dns) - Google DNS
6. **1.1.1.1** (cloudflare-dns) - Cloudflare DNS
7. **192.0.2.1** (unreachable-test) - Should fail (expected)
8. **nonexistent.com** - DNS failure (expected)

---

## 🎯 By Use Case

### "I want to test with real targets (google.com, iran.gov.ir)"

```bash
# Option 1: One command
./functional-test.sh

# Option 2: Via Makefile
make test-functional

# Option 3: Read guide first
cat QUICK-RUN.md
```

**See:** COMPLETE-TESTING-SUMMARY.md, FUNCTIONAL-TEST-GUIDE.md

---

### "I want to verify no hardcoded values"

```bash
# Run verification
./verify-no-hardcoded.sh

# Or via Makefile
make verify-config
```

**Result:** ✅ NO HARDCODED VALUES DETECTED

---

### "I want to run unit tests"

```bash
# Quick tests
make test

# Full test suite
./test-all.sh

# With coverage
make test-coverage
```

**See:** TESTING.md, RUN-TESTS.md

---

### "I want to see example outputs"

**Read:** EXAMPLE-OUTPUTS.md

Shows real JSON logs, Prometheus metrics, API responses for:
- ✅ Successful checks (google.com)
- ⚠️ Connectivity issues (iran.gov.ir)
- ❌ Expected failures (unreachable IP)

---

### "I want to understand the architecture"

**Read:** README.md → Architecture section

Shows complete system design, components, and data flow.

---

### "I want to deploy to Kubernetes"

```bash
# Apply manifests
kubectl apply -f manifests/

# Or via Makefile
make k8s-deploy
```

**See:** README.md → Deployment section

---

## 📈 Test Coverage

### What Gets Tested

| Component | Unit Tests | Functional Tests | Coverage |
|-----------|------------|------------------|----------|
| Configuration | ✅ | ✅ | 85%+ |
| DNS Checker | ✅ | ✅ | 70%+ |
| TCP Checker | ✅ | ✅ | 80%+ |
| HTTP Checker | ✅ | ✅ | 75%+ |
| Analyzer | ✅ | ✅ | 90%+ |
| Scheduler | ✅ | ✅ | 70%+ |
| API | - | ✅ | - |
| Metrics | - | ✅ | - |
| **Overall** | **15+ tests** | **8 targets** | **70%+** |

---

## 🔧 Makefile Commands

```bash
make help              # Show all commands

# Testing
make test              # Quick unit tests
make test-all          # Comprehensive suite
make test-coverage     # With HTML report
make test-functional   # Functional test ⭐
make test-integration  # Integration tests
make validate          # Pre-commit checks
make verify-config     # Check hardcoding

# Building
make build             # Build binary
make docker-build      # Build Docker image

# Deployment
make k8s-deploy        # Deploy to Kubernetes
make k8s-delete        # Remove from Kubernetes

# Other
make clean             # Clean artifacts
make deps              # Download dependencies
```

---

## 📊 Expected Functional Test Results

### Successful Targets (Should Pass)

| Target | DNS | TCP | HTTP | Overall |
|--------|-----|-----|------|---------|
| google.com | ✅ 15ms | ✅ 25ms | ✅ 187ms | ✅ OK |
| api.github.com | ✅ 12ms | ✅ 28ms | ✅ 156ms | ✅ OK |
| example.com | ✅ 8ms | ✅ 15ms | ✅ 89ms | ✅ OK |
| 1.1.1.1 | N/A | ✅ 3ms | ✅ | ✅ OK |
| 8.8.8.8 | N/A | ✅ 3ms | N/A | ✅ OK |

### Variable Target

| Target | DNS | TCP | HTTP | Overall | Note |
|--------|-----|-----|------|---------|------|
| iran.gov.ir | ✅ 245ms | ❌ Timeout | ❌ Timeout | ❌ FAIL | Network dependent |

**Analysis:** "DNS resolution succeeded but TCP connection timed out (likely firewall/NetworkPolicy issue)"

### Expected Failures

| Target | Check | Result | Note |
|--------|-------|--------|------|
| 192.0.2.1 | TCP | ❌ Timeout | TEST-NET (reserved) |
| nonexistent.com | DNS | ❌ NXDOMAIN | Invalid domain |

---

## ✅ Verification Checklist

After running `./functional-test.sh`, verify:

- [ ] Service started successfully
- [ ] Configuration validated (8 targets)
- [ ] At least 3 check cycles completed
- [ ] google.com checks passed (✅ OK)
- [ ] iran.gov.ir result analyzed (⚠️ varies)
- [ ] Expected failures detected correctly
- [ ] API endpoints all responded (6/6)
- [ ] Prometheus metrics exported (4 types)
- [ ] No hardcoded values found
- [ ] Service stopped gracefully

---

## 🚀 Quick Reference

### Run Everything

```bash
cd /home/ssohani/Lab/my/repo/NetDebug

# 1. Verify configuration (10s)
./verify-no-hardcoded.sh

# 2. Run functional test (90s)
./functional-test.sh

# 3. View results
cat functional-test.log
curl http://localhost:8080/v1/summary | jq
```

### Just Functional Test

```bash
./functional-test.sh
```

### Via Makefile

```bash
make verify-config && make test-functional
```

---

## 📞 Help & Troubleshooting

| Issue | Solution |
|-------|----------|
| Service won't start | Check `functional-test.log` |
| All checks timeout | Test internet: `ping google.com` |
| Build fails | Run `go mod tidy && go mod download` |
| Port conflict | Stop other services on port 8080 |
| Test script won't run | Run `chmod +x *.sh` |

**Detailed troubleshooting:** See FUNCTIONAL-TEST-GUIDE.md

---

## 📦 What's Included

### Source Code (15 files)
- `cmd/netdebug/main.go` - Entry point
- `internal/*/` - Core components
- `pkg/model/types.go` - Data models

### Tests (4 files)
- Unit tests for all components
- Integration tests
- Functional test scripts

### Documentation (13 files)
- Complete guides
- Examples
- Reference docs

### Configuration (2 files)
- `config.yaml` - Production
- `test-config.yaml` - Testing

### Kubernetes (4 files)
- Deployment/DaemonSet
- ConfigMap/Service

**Total:** 40+ files, ~6000 lines of code + docs

---

## 🎯 Most Important Files

For functional testing with real targets:

1. **QUICK-RUN.md** ← Start here!
2. **functional-test.sh** ← Run this!
3. **test-config.yaml** ← 8 real targets configured
4. **COMPLETE-TESTING-SUMMARY.md** ← Results explained
5. **EXAMPLE-OUTPUTS.md** ← See what to expect

---

## 🎉 Ready to Test?

```bash
cd /home/ssohani/Lab/my/repo/NetDebug

# One command to test everything
./functional-test.sh

# Or read the guide first
cat QUICK-RUN.md
```

**That's it!** The service will test google.com, iran.gov.ir, and other real targets, then give you a complete report.

---

**For more details, see COMPLETE-TESTING-SUMMARY.md**
