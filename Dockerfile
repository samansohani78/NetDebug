# Multi-stage Dockerfile for NetDebug
# Using golang:1.25.5 as specified

# Stage 1: Builder
FROM golang:1.25-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags='-w -s -extldflags "-static"' \
    -o /netdebug \
    ./cmd/netdebug

# Stage 2: Runtime (Alpine with network tools)
# Using Alpine instead of distroless to include traceroute/mtr
FROM alpine:3.19

# Install runtime dependencies
RUN apk add --no-cache \
    ca-certificates \
    mtr \
    traceroute \
    bind-tools \
    && adduser -D -u 10001 netdebug

# Copy binary from builder
COPY --from=builder /netdebug /usr/local/bin/netdebug

# Create config directory
RUN mkdir -p /etc/netdebug && chown netdebug:netdebug /etc/netdebug

# Switch to non-root user
USER netdebug

# Expose API port
EXPOSE 8080

# Set entrypoint
ENTRYPOINT ["/usr/local/bin/netdebug"]

# Default arguments
CMD ["-config", "/etc/netdebug/config.yaml"]

# Metadata
LABEL maintainer="netdebug"
LABEL description="Kubernetes Network Debugging Service"
LABEL version="1.0.0"

# Note on image choice:
# We use Alpine instead of distroless because:
# 1. Heavy diagnostics require mtr/traceroute binaries
# 2. DNS debugging benefits from dig/nslookup tools
# 3. Minimal security tradeoff: image runs as non-root user (uid 10001)
# 4. Image size: ~20MB vs ~2MB (acceptable for functionality gained)
#
# If heavy diagnostics are disabled, consider switching to:
# FROM gcr.io/distroless/static-debian12
# for minimal attack surface (~2MB image)
