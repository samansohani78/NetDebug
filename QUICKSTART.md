# Quick Start Guide

This guide will help you get NetDebug up and running in 5 minutes.

## Prerequisites

- Go 1.25.5 or later installed
- Docker (for containerized deployment)
- Kubernetes cluster (for K8s deployment)

## Local Development

### 1. Clone and Build

```bash
# Navigate to the project directory
cd NetDebug

# Download dependencies
go mod download

# Build the binary
make build
```

### 2. Configure

Edit `config.yaml` to add your targets:

```yaml
targets:
  - name: "my-api"
    type: "domain"
    value: "api.example.com"
    ports: [443]
    http:
      url: "https://api.example.com/health"
      expected_status: [200]
```

### 3. Run

```bash
# Run locally
make run

# Or run directly
./netdebug -config config.yaml
```

### 4. Check Results

In another terminal:

```bash
# Check health
curl http://localhost:8080/healthz

# View metrics
curl http://localhost:8080/metrics

# List targets
curl http://localhost:8080/v1/targets | jq

# View summary
curl http://localhost:8080/v1/summary | jq
```

## Docker Deployment

### 1. Build Image

```bash
make docker-build
```

### 2. Run Container

```bash
docker run -d \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/etc/netdebug/config.yaml:ro \
  --name netdebug \
  netdebug:latest
```

### 3. View Logs

```bash
docker logs -f netdebug
```

### 4. Stop Container

```bash
docker stop netdebug
docker rm netdebug
```

## Kubernetes Deployment

### 1. Update ConfigMap

Edit `manifests/configmap.yaml` with your targets.

### 2. Deploy

```bash
# Deploy as a single pod
make k8s-deploy

# OR deploy as DaemonSet (one pod per node)
make k8s-deploy-daemonset
```

### 3. Verify Deployment

```bash
# Check pods
kubectl get pods -l app=netdebug

# View logs
kubectl logs -l app=netdebug -f

# Check service
kubectl get svc netdebug
```

### 4. Access API

```bash
# Port forward
make k8s-port-forward

# In another terminal, access the API
curl http://localhost:8080/v1/targets
```

### 5. Integrate with Prometheus

Add these annotations to your pod (already included in manifests):

```yaml
annotations:
  prometheus.io/scrape: "true"
  prometheus.io/port: "8080"
  prometheus.io/path: "/metrics"
```

Prometheus will automatically discover and scrape the metrics.

## Common Use Cases

### Monitor External Services

```yaml
targets:
  - name: "google"
    type: "domain"
    value: "google.com"
    ports: [443]
    http:
      url: "https://google.com/"
      expected_status: [200, 301]
```

### Monitor Internal Kubernetes Services

```yaml
targets:
  - name: "my-service"
    type: "domain"
    value: "my-service.default.svc.cluster.local"
    ports: [8080]
    http:
      url: "http://my-service.default.svc.cluster.local:8080/health"
      expected_status: [200]
```

### Monitor DNS Servers

```yaml
targets:
  - name: "cloudflare-dns"
    type: "ip"
    value: "1.1.1.1"
    ports: [53]
```

### Troubleshoot DNS Issues

```yaml
global:
  dns:
    default_mode: explicit
    explicit_resolvers:
      - "1.1.1.1:53"
      - "8.8.8.8:53"
    fallback_resolvers:
      - "9.9.9.9:53"
```

### Enable Heavy Diagnostics

```yaml
global:
  heavy_checks:
    enabled: true
    trigger:
      consecutive_failures: 3      # Trigger after 3 failures
      latency_p95_ms_threshold: 1000  # Trigger if P95 > 1s
    cooldown: 10m                  # Don't repeat within 10min
```

## Monitoring Best Practices

### 1. Set Appropriate Intervals

- **Production**: 60s (default)
- **Development**: 30s
- **Critical services**: 10s

### 2. Configure Concurrency

- **Small deployments** (< 10 targets): 10
- **Medium deployments** (10-50 targets): 50
- **Large deployments** (> 50 targets): 100

### 3. Use Jitter

Always use jitter (5-10s) to prevent thundering herd:

```yaml
global:
  interval: 60s
  jitter: 5s
```

### 4. Set Realistic Timeouts

```yaml
timeout:
  dns: 2s      # DNS should be fast
  tcp: 3s      # TCP connection
  http: 5s     # HTTP request + response
  trace: 15s   # Traceroute can be slow
```

## Prometheus Queries

### Success Rate

```promql
sum(rate(netdebug_check_success{check="overall"}[5m])) by (target)
```

### Failure Count by Reason

```promql
sum(rate(netdebug_fail_total[5m])) by (target, reason)
```

### P95 Latency

```promql
histogram_quantile(0.95, sum(rate(netdebug_check_duration_seconds_bucket[5m])) by (target, le))
```

### Time Since Last Success

```promql
time() - netdebug_last_success_timestamp
```

## Grafana Dashboard

Import the Prometheus queries above into Grafana:

1. Success rate panel (graph)
2. Failure breakdown panel (table)
3. Latency panel (heatmap)
4. Last success panel (stat)

## Alerting Rules

### Critical: Target Down

```yaml
- alert: TargetDown
  expr: |
    netdebug_check_success{check="overall"} == 0
  for: 5m
  labels:
    severity: critical
  annotations:
    summary: "Target {{ $labels.target }} is down"
```

### Warning: High Latency

```yaml
- alert: HighLatency
  expr: |
    histogram_quantile(0.95, sum(rate(netdebug_check_duration_seconds_bucket[5m])) by (target, le)) > 1
  for: 10m
  labels:
    severity: warning
  annotations:
    summary: "Target {{ $labels.target }} has high latency"
```

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Check [manifests/](manifests/) for Kubernetes deployment options
- Review [internal/](internal/) for implementation details
- Run tests with `make test`
- Explore the API with `curl http://localhost:8080/v1/targets`

## Troubleshooting

See the [Troubleshooting section](README.md#troubleshooting) in the main README.
