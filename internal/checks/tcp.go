package checks

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/ssohani/netdebug/pkg/model"
)

// TCPChecker performs TCP connectivity checks
type TCPChecker struct {
	timeout time.Duration
}

// NewTCPChecker creates a new TCP checker
func NewTCPChecker(timeout time.Duration) *TCPChecker {
	return &TCPChecker{
		timeout: timeout,
	}
}

// Check performs TCP connectivity checks for the given IPs and ports
func (t *TCPChecker) Check(ctx context.Context, ips []string, ports []int) []model.TCPResult {
	var results []model.TCPResult

	for _, ip := range ips {
		for _, port := range ports {
			result := t.checkSingle(ctx, ip, port)
			results = append(results, result)
		}
	}

	return results
}

// checkSingle performs a single TCP connectivity check
func (t *TCPChecker) checkSingle(ctx context.Context, ip string, port int) model.TCPResult {
	start := time.Now()

	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()

	result := model.TCPResult{
		IP:   ip,
		Port: port,
	}

	dialer := &net.Dialer{
		Timeout: t.timeout,
	}

	addr := fmt.Sprintf("%s:%d", ip, port)
	conn, err := dialer.DialContext(ctx, "tcp", addr)

	result.Latency = time.Since(start)

	if err != nil {
		result.Connected = false
		result.Error = err.Error()
		result.ErrorCategory = classifyTCPError(err)
	} else {
		result.Connected = true
		conn.Close()
	}

	return result
}

// classifyTCPError categorizes TCP connection errors
func classifyTCPError(err error) model.ErrorCategory {
	if err == nil {
		return model.ErrorNone
	}

	errStr := strings.ToLower(err.Error())

	if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "deadline exceeded") {
		return model.ErrorTCPTimeout
	}
	if strings.Contains(errStr, "connection refused") {
		return model.ErrorTCPRefused
	}
	if strings.Contains(errStr, "network is unreachable") {
		return model.ErrorNetworkUnreachable
	}
	if strings.Contains(errStr, "no route to host") {
		return model.ErrorNoRoute
	}

	return model.ErrorTCPTimeout
}
