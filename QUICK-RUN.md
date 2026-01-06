# Quick Run Guide - NetDebug Functional Test

## 🚀 Run Complete Functional Test in 2 Minutes

### What You'll Test
- ✅ google.com (DNS, TCP, HTTP)
- ⚠️ iran.gov.ir (connectivity may vary)
- ✅ api.github.com (public API)
- ✅ DNS servers (1.1.1.1, 8.8.8.8)
- ❌ Unreachable targets (expected failures)

### Prerequisites
```bash
# Check Go version
go version
# Should show: go1.25.5 or later
```

---

## Option 1: One Command (Fastest)

```bash
cd /home/ssohani/Lab/my/repo/NetDebug && chmod +x functional-test.sh && ./functional-test.sh
```

**Time:** 90 seconds
**Output:** Complete test report with all results

---

## Option 2: Via Makefile

```bash
cd /home/ssohani/Lab/my/repo/NetDebug

# Check configuration first
make verify-config

# Run functional test
make test-functional
```

---

## Option 3: Step by Step

```bash
cd /home/ssohani/Lab/my/repo/NetDebug

# 1. Verify no hardcoded values (10 seconds)
chmod +x verify-no-hardcoded.sh
./verify-no-hardcoded.sh

# 2. Run functional test (90 seconds)
chmod +x functional-test.sh
./functional-test.sh
```

---

## What Happens

```
[1/8] Checking prerequisites... ✓
[2/8] Validating configuration... ✓
      - 8 targets configured
      - All settings from YAML
[3/8] Building service... ✓
[4/8] Starting service... ✓
      - Service running on port 8080
[5/8] Running checks for 90s... ✓
      - google.com: OK
      - iran.gov.ir: FAIL (timeout - expected)
      - github.com: OK
      - DNS servers: OK
      - Unreachable: FAIL (expected)
[6/8] Testing API endpoints... ✓
      - /healthz: OK
      - /readyz: OK
      - /v1/summary: OK
      - /v1/targets: OK
      - /metrics: OK
[7/8] Validating metrics... ✓
      - netdebug_check_success: Found
      - netdebug_check_duration: Found
      - netdebug_fail_total: Found
[8/8] Analyzing results... ✓
      - Check cycles: 3
      - Errors: < 10
      - Service: Stable

✓ FUNCTIONAL TEST PASSED
```

---

## Expected Results

### ✅ Working Targets
- **google.com:** All checks pass (~300ms)
- **api.github.com:** All checks pass (~200ms)
- **example.com:** All checks pass (~120ms)
- **1.1.1.1:** TCP DNS checks pass (~5ms)
- **8.8.8.8:** TCP DNS checks pass (~5ms)

### ⚠️ Variable Target
- **iran.gov.ir:** May timeout due to network/firewall
  - DNS: Usually works (200-500ms)
  - TCP: Often times out (expected)
  - Analysis: "Firewall/NetworkPolicy issue"

### ❌ Expected Failures
- **192.0.2.1:** Network unreachable (TEST-NET)
- **nonexistent.com:** DNS NXDOMAIN

---

## Verify Configuration

```bash
# Check that nothing is hardcoded
./verify-no-hardcoded.sh

# Expected output:
✓ 1. No hardcoded IP addresses
✓ 2. No hardcoded domains
✓ 3. No hardcoded ports
✓ 4. Using timeout configuration
✓ 5. No hardcoded credentials
✓ 6. User agent from config

✓ NO HARDCODED VALUES DETECTED
```

---

## View Results

### During Test
```bash
# In another terminal
tail -f functional-test.log
```

### After Test
```bash
# Summary
curl http://localhost:8080/v1/summary | jq

# Specific target
curl http://localhost:8080/v1/targets/google-https | jq

# Metrics
curl http://localhost:8080/metrics
```

---

## Troubleshooting

### Service won't start
```bash
# Check if port is free
lsof -i :8080

# View logs
cat functional-test.log
```

### All checks timeout
```bash
# Test your internet
ping google.com
curl -I https://google.com
```

### Build fails
```bash
# Update dependencies
go mod tidy
go mod download

# Try again
go build ./cmd/netdebug
```

---

## Quick Commands

```bash
# Just verify config
make verify-config

# Just functional test
make test-functional

# Both
make verify-config && make test-functional

# Clean up
make clean
```

---

## Success Criteria

Test PASSES if:
- ✅ Service starts
- ✅ At least 2 check cycles complete
- ✅ google.com checks pass
- ✅ API endpoints respond
- ✅ Metrics are exported
- ✅ No crashes

---

## Files Generated

After running:
- `functional-test.log` - Complete service logs
- `netdebug` - Compiled binary

---

## Next Steps

After successful test:
1. Review `COMPLETE-TESTING-SUMMARY.md`
2. Check `EXAMPLE-OUTPUTS.md` for output examples
3. See `FUNCTIONAL-TEST-GUIDE.md` for details
4. Deploy: `kubectl apply -f manifests/`

---

**Ready?**

```bash
cd /home/ssohani/Lab/my/repo/NetDebug
./functional-test.sh
```

That's it! 🎯
