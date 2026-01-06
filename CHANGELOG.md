# Changelog

All notable changes to NetDebug will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2024-01-01

### Added
- Initial release of NetDebug
- DNS resolution checks with multiple resolver support
  - Default resolver (pod's /etc/resolv.conf)
  - Explicit resolvers
  - Fallback resolvers
  - A and AAAA query support
  - IPv4/IPv6 preference
- TCP connectivity checks
  - Connection timeout detection
  - Error classification (refused, timeout, unreachable, no route)
- HTTP/HTTPS checks
  - Custom headers and user agent
  - Status code validation
  - TLS error detection
  - Optional body snippets
  - Redirect control
- Event-driven heavy diagnostics
  - Traceroute/MTR integration
  - Trigger on consecutive failures
  - Trigger on high latency (P95)
  - Cooldown mechanism to prevent spam
- Intelligent analysis engine
  - Root cause inference with heuristics
  - Actionable recommendations
  - Severity classification (OK, DEGRADED, FAIL)
  - Error categorization
- Prometheus metrics
  - `netdebug_check_success` - Success/failure indicator
  - `netdebug_check_duration_seconds` - Check duration histogram
  - `netdebug_fail_total` - Total failure counter by reason
  - `netdebug_last_success_timestamp` - Last success timestamp
- HTTP API
  - `/healthz` - Liveness probe
  - `/readyz` - Readiness probe
  - `/metrics` - Prometheus metrics
  - `/v1/targets` - List all targets
  - `/v1/targets/{name}` - Get target details
  - `/v1/summary` - Overall summary
- Result storage
  - Ring buffer with configurable size
  - Per-target statistics
  - P95 latency calculation
  - Consecutive failure tracking
- Scheduler
  - Configurable check interval
  - Jitter to prevent thundering herd
  - Bounded concurrency with semaphore
  - Graceful shutdown
  - Context-based timeout enforcement
- Configuration system
  - YAML configuration file
  - Comprehensive validation
  - Hot-reload ready (reload on startup)
- Structured JSON logging
  - Complete diagnostic context
  - Pod/node metadata via Downward API
  - Configurable log levels
- Kubernetes support
  - Deployment manifest
  - DaemonSet manifest
  - ConfigMap for configuration
  - Service for API access
  - Non-root container (UID 10001)
  - Security context with dropped capabilities
  - Liveness and readiness probes
- Docker support
  - Multi-stage build
  - Alpine-based runtime (~20MB)
  - Includes mtr and traceroute tools
- Testing
  - Unit tests for configuration
  - Unit tests for analyzers
  - HTTP checker tests with httptest
  - Integration tests for scheduler
- Documentation
  - Comprehensive README
  - Quick Start Guide
  - Architecture diagrams
  - Configuration examples
  - Prometheus query examples
  - Troubleshooting guide
- Build tooling
  - Makefile with common targets
  - Go modules support
  - Docker build support

### Security
- Runs as non-root user (UID 10001)
- Drops all capabilities by default
- Read-only root filesystem where possible
- Seccomp profile: RuntimeDefault
- No RBAC permissions required

### Performance
- Bounded concurrency prevents resource exhaustion
- Ring buffer prevents unbounded memory growth
- Context-based timeouts prevent hanging operations
- Jitter spreads load evenly
- Connection pooling for HTTP checks

### Known Limitations
- ICMP ping is placeholder only (requires CAP_NET_RAW)
- Custom DNS resolver may not support all DNS features
- DNSSEC validation not implemented
- Heavy diagnostics require external tools (mtr/traceroute)
- No per-target rate limiting
- Uses Alpine instead of distroless (for diagnostic tools)

## [Unreleased]

### Planned
- ICMP ping implementation
- Hot configuration reload
- Per-target rate limiting
- gRPC health check support
- Packet capture on demand
- DNS cache analysis
- BGP route information
- Service mesh awareness
- Multi-cluster support
- Alert manager integration
