# NetDebug - Kubernetes Network Debugging Service

A production-ready network debugging and diagnostics service designed for Kubernetes environments. NetDebug performs periodic network checks, analyzes failures, and provides deep insights into network connectivity issues through Prometheus metrics, structured JSON logs, and an HTTP API.

## Features

- **Multi-Layer Network Diagnostics**: DNS, TCP, HTTP/HTTPS, and optional ICMP checks
- **Intelligent Analysis**: Root cause inference with actionable recommendations
- **Event-Driven Heavy Diagnostics**: Traceroute/MTR triggered only when needed
- **Prometheus Metrics**: Full observability with custom metrics
- **Structured Logging**: JSON-formatted logs with complete diagnostic context
- **HTTP API**: Inspect current and historical check results
- **Production-Ready**: Graceful shutdown, bounded concurrency, no memory leaks
- **Flexible Deployment**: Run as Deployment or DaemonSet

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Scheduler                            │
│  (Orchestrates checks with interval + jitter + concurrency) │
└───────────────────┬─────────────────────────────────────────┘
                    │
        ┌───────────┼───────────┬───────────┐
        │           │           │           │
        ▼           ▼           ▼           ▼
    ┌──────┐   ┌──────┐   ┌──────┐   ┌──────┐
    │ DNS  │   │ TCP  │   │ HTTP │   │Heavy │
    │Check │   │Check │   │Check │   │Diag  │
    └──┬───┘   └──┬───┘   └──┬───┘   └──┬───┘
       │          │          │          │
       └──────────┴──────────┴──────────┘
                    │
                    ▼
            ┌───────────────┐
            │   Analyzer    │
            │ (Root Cause)  │
            └───────┬───────┘
                    │
        ┌───────────┼───────────┐
        │           │           │
        ▼           ▼           ▼
   ┌────────┐  ┌────────┐  ┌────────┐
   │ Store  │  │Metrics │  │  Logs  │
   └────────┘  └────────┘  └────────┘
        │           │           │
        ▼           ▼           ▼
   ┌────────┐  ┌────────┐  ┌────────┐
   │HTTP API│  │/metrics│  │ stdout │
   └────────┘  └────────┘  └────────┘
```

### Components

- **Scheduler**: Orchestrates periodic checks with configurable interval, jitter, and concurrency control
- **DNS Checker**: Multi-resolver support (default, explicit, fallback) with A/AAAA queries
- **TCP Checker**: Connection tests with detailed error classification
- **HTTP Checker**: Full HTTP/HTTPS support with TLS validation and status code verification
- **Heavy Diagnostics**: Event-driven traceroute/mtr (triggered by failures or high latency)
- **Analyzer**: Applies heuristics to infer root causes and provide recommendations
- **Result Store**: Ring buffer storing last N results per target
- **Metrics Exporter**: Prometheus-compatible metrics endpoint
- **HTTP API**: RESTful API for health checks and result inspection

## Configuration

Configuration is loaded from a YAML file (default: `/etc/netdebug/config.yaml`).

### Example Configuration

```yaml
global:
  interval: 60s
  jitter: 5s
  concurrency: 50

  timeout:
    dns: 2s
    tcp: 3s
    http: 5s
    trace: 15s

  heavy_checks:
    enabled: true
    trigger:
      consecutive_failures: 3
      latency_p95_ms_threshold: 1500
    cooldown: 10m

  dns:
    default_mode: resolv_conf   # resolv_conf | explicit
    explicit_resolvers:
      - "1.1.1.1:53"
      - "8.8.8.8:53"
    fallback_resolvers:
      - "9.9.9.9:53"
    query_types: ["A", "AAAA"]
    prefer_ipv4: true

  http:
    method: "GET"
    follow_redirects: false
    user_agent: "netdebug/1.0"
    headers:
      Accept: "*/*"

  output:
    log_level: "info"
    log_json: true
    include_body_snippet: false
    body_snippet_max_bytes: 256

targets:
  - name: "google"
    type: "domain"
    value: "google.com"
    ports: [80, 443]
    http:
      url: "https://google.com/"
      expected_status: [200, 301, 302]

  - name: "kubernetes-api"
    type: "domain"
    value: "kubernetes.default.svc.cluster.local"
    ports: [443]
    http:
      url: "https://kubernetes.default.svc.cluster.local/healthz"
      expected_status: [200, 401]

  - name: "public-dns"
    type: "ip"
    value: "1.1.1.1"
    ports: [53]
```

### Configuration Options

#### Global Settings
- `interval`: Time between check cycles
- `jitter`: Random delay added before each target check
- `concurrency`: Maximum number of concurrent checks
- `timeout`: Timeouts for each check type (dns, tcp, http, trace)

#### Heavy Checks
- `enabled`: Enable/disable event-driven heavy diagnostics
- `trigger.consecutive_failures`: Trigger after N consecutive failures
- `trigger.latency_p95_ms_threshold`: Trigger when P95 latency exceeds threshold (ms)
- `cooldown`: Minimum time between heavy diagnostics for the same target

#### DNS Settings
- `default_mode`: `resolv_conf` (use pod's DNS) or `explicit` (use specified resolvers)
- `explicit_resolvers`: List of DNS servers to query
- `fallback_resolvers`: Fallback DNS servers if primary fails
- `query_types`: DNS query types (A, AAAA)
- `prefer_ipv4`: Prefer IPv4 addresses when both are available

#### Target Configuration
- `name`: Unique target identifier
- `type`: `domain` or `ip`
- `value`: Domain name or IP address
- `ports`: TCP ports to check
- `http`: Optional HTTP check configuration
  - `url`: Full URL to check
  - `expected_status`: List of acceptable HTTP status codes

## Prometheus Metrics

NetDebug exposes the following metrics on `/metrics`:

### Core Metrics

```prometheus
# Check success indicator (1 = success, 0 = failure)
netdebug_check_success{target="google", check="dns"} 1

# Check duration histogram
netdebug_check_duration_seconds{target="google", check="dns"} 0.023

# Total failure count by reason
netdebug_fail_total{target="google", check="tcp", reason="TCP_TIMEOUT"} 5

# Last successful check timestamp
netdebug_last_success_timestamp{target="google"} 1704067200
```

### Labels
- `target`: Target name from configuration
- `check`: Check type (dns, tcp, http, overall)
- `reason`: Error category (DNS_FAILURE, TCP_TIMEOUT, HTTP_BAD_STATUS, etc.)

## HTTP API

NetDebug exposes a RESTful API on port 8080:

### Endpoints

#### Health Checks
```bash
GET /healthz         # Liveness probe
GET /readyz          # Readiness probe
```

#### Metrics
```bash
GET /metrics         # Prometheus metrics
```

#### Target Inspection
```bash
GET /v1/targets      # List all targets with summaries
GET /v1/targets/{name}  # Get all results for a specific target
GET /v1/summary      # Overall summary with severity counts
```

### Example Responses

**GET /v1/targets**
```json
[
  {
    "name": "google",
    "type": "domain",
    "value": "google.com",
    "last_check": "2024-01-01T12:00:00Z",
    "last_success": "2024-01-01T12:00:00Z",
    "severity": "OK",
    "consecutive_fails": 0,
    "total_checks": 100,
    "success_rate": 0.99
  }
]
```

**GET /v1/summary**
```json
{
  "total_targets": 3,
  "severity_counts": {
    "OK": 2,
    "DEGRADED": 1,
    "FAIL": 0
  },
  "targets": [...]
}
```

## Error Categories

NetDebug classifies all network errors into specific categories:

- `DNS_FAILURE`: DNS resolution failed
- `DNS_SLOW`: DNS resolution succeeded but was slow
- `TCP_TIMEOUT`: TCP connection timed out
- `TCP_REFUSED`: TCP connection refused
- `HTTP_TIMEOUT`: HTTP request timed out
- `HTTP_BAD_STATUS`: HTTP returned unexpected status code
- `TLS_FAILED`: TLS handshake failed
- `ROUTE_CHANGE`: Network route changed
- `PACKET_LOSS_SUSPECTED`: Packet loss detected
- `NETWORK_UNREACHABLE`: Network unreachable
- `NO_ROUTE`: No route to host

## Root Cause Heuristics

NetDebug applies intelligent heuristics to infer probable root causes:

### DNS Issues
- **DNS fails with default resolver, succeeds with 8.8.8.8**
  - Root Cause: "DNS resolution failed with default resolver (likely CoreDNS/kube-dns issue)"
  - Recommendation: "Check CoreDNS logs and configuration in the cluster"

### Network Issues
- **DNS OK + TCP timeout**
  - Root Cause: "DNS resolution succeeded but TCP connection timed out (likely firewall/NetworkPolicy issue)"
  - Recommendation: "Check NetworkPolicies, firewall rules, and ensure target service is running"

- **DNS OK + TCP refused**
  - Root Cause: "TCP connection refused (service not listening on port)"
  - Recommendation: "Verify service is running and listening on the specified port"

### Application Issues
- **TCP OK + HTTP fails**
  - Root Cause: "TCP connection succeeded but HTTP check failed"
  - Recommendation: "Investigate application layer: ingress, service mesh, or application itself"

- **TLS handshake failed**
  - Root Cause: "TLS handshake failed (certificate or TLS configuration issue)"
  - Recommendation: "Check TLS certificates, validity, and cipher suite compatibility"

## Deployment

### Build Docker Image

```bash
docker build -t netdebug:latest .
```

### Deploy to Kubernetes

#### As a Deployment
```bash
kubectl apply -f manifests/configmap.yaml
kubectl apply -f manifests/deployment.yaml
kubectl apply -f manifests/service.yaml
```

#### As a DaemonSet
```bash
kubectl apply -f manifests/configmap.yaml
kubectl apply -f manifests/daemonset.yaml
kubectl apply -f manifests/service.yaml
```

### Access the API

```bash
# Port-forward to access locally
kubectl port-forward svc/netdebug 8080:8080

# Check health
curl http://localhost:8080/healthz

# View metrics
curl http://localhost:8080/metrics

# List targets
curl http://localhost:8080/v1/targets

# Get target details
curl http://localhost:8080/v1/targets/google
```

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/analyzer/
go test ./internal/checks/
go test ./internal/config/
```

## Development

### Prerequisites

- Go 1.25.5 or later
- Docker
- Kubernetes cluster (for deployment)

### Project Structure

```
.
├── cmd/
│   └── netdebug/
│       └── main.go              # Main entry point
├── internal/
│   ├── analyzer/                # Root cause analysis
│   ├── api/                     # HTTP API server
│   ├── checks/                  # Check implementations
│   │   ├── dns.go
│   │   ├── tcp.go
│   │   ├── http.go
│   │   └── heavy.go
│   ├── config/                  # Configuration loader
│   ├── metrics/                 # Prometheus metrics
│   ├── scheduler/               # Check orchestration
│   └── store/                   # Result storage
├── pkg/
│   └── model/                   # Data models
├── manifests/                   # Kubernetes manifests
│   ├── configmap.yaml
│   ├── deployment.yaml
│   ├── daemonset.yaml
│   └── service.yaml
├── Dockerfile                   # Multi-stage Docker build
├── config.yaml                  # Sample configuration
├── go.mod
├── go.sum
└── README.md
```

### Building Locally

```bash
# Initialize dependencies
go mod download

# Build binary
go build -o netdebug ./cmd/netdebug

# Run locally
./netdebug -config config.yaml
```

## Security Considerations

### Container Security
- Runs as non-root user (UID 10001)
- Uses read-only root filesystem where possible
- Drops all capabilities by default
- CAP_NET_RAW only required for ICMP ping (optional)
- Seccomp profile: RuntimeDefault

### Network Access
- No RBAC permissions required
- Only needs network egress to targets
- Optionally uses Kubernetes Downward API for pod metadata

### Image Choice
The service uses Alpine Linux instead of distroless because:
1. Heavy diagnostics require `mtr` and `traceroute` binaries
2. DNS debugging benefits from `dig` and `nslookup` tools
3. Minimal security tradeoff: runs as non-root with dropped capabilities
4. Image size: ~20MB vs ~2MB (acceptable for functionality gained)

If heavy diagnostics are disabled, consider switching to `gcr.io/distroless/static-debian12` for minimal attack surface.

## Known Limitations

1. **ICMP Ping**: Currently placeholder implementation. Requires CAP_NET_RAW capability.

2. **DNS Resolution**:
   - Custom resolver implementation may not support all DNS features
   - DNSSEC validation not implemented

3. **Heavy Diagnostics**:
   - Requires `mtr` or `traceroute` in container
   - Output parsing is best-effort
   - May not work in all network environments

4. **TLS Verification**: Uses Go's default certificate pool. Custom CA certificates require mounting.

5. **Memory Bounds**: Ring buffer stores last 100 results per target by default. Configure based on target count and available memory.

6. **Concurrency**: Global concurrency limit applies to all targets. No per-target rate limiting.

## Troubleshooting

### No metrics appearing
- Check that Prometheus is scraping the correct port (8080)
- Verify the service selector matches pod labels
- Ensure at least one check cycle has completed

### DNS resolution failures
- Verify DNS servers are reachable from the pod
- Check CoreDNS logs: `kubectl logs -n kube-system -l k8s-app=kube-dns`
- Test with explicit resolvers in configuration

### Heavy diagnostics not triggering
- Check `heavy_checks.enabled` is true
- Verify cooldown period hasn't been triggered recently
- Ensure thresholds are configured appropriately
- Check that `mtr` or `traceroute` is available in container

### High memory usage
- Reduce ring buffer size in store configuration
- Lower concurrency setting
- Reduce number of targets
- Disable body snippets in HTTP checks

## Performance Tuning

### For Large Deployments (100+ targets)
```yaml
global:
  interval: 120s       # Increase interval
  concurrency: 100     # Increase concurrency
  jitter: 30s          # Increase jitter to spread load

  heavy_checks:
    enabled: true
    cooldown: 30m      # Longer cooldown
```

### For Low-Latency Monitoring
```yaml
global:
  interval: 10s        # Frequent checks
  concurrency: 20      # Moderate concurrency
  jitter: 1s           # Low jitter

  timeout:
    dns: 1s
    tcp: 2s
    http: 3s
```

## Contributing

Contributions welcome! Please ensure:
- All tests pass: `go test ./...`
- Code is formatted: `go fmt ./...`
- Lint is clean: `golangci-lint run`
- Documentation is updated

## License

This project is provided as-is for educational and operational purposes.

## Support

For issues, questions, or contributions, please use the GitHub issue tracker.
