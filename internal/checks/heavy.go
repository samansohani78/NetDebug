package checks

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/ssohani/netdebug/pkg/model"
)

const (
	maxOutputSize = 8 * 1024 // 8KB max output
)

// HeavyChecker performs heavy diagnostics like traceroute/mtr
type HeavyChecker struct {
	timeout       time.Duration
	cooldownMap   map[string]time.Time
	cooldownMutex sync.RWMutex
	cooldown      time.Duration
}

// NewHeavyChecker creates a new heavy diagnostics checker
func NewHeavyChecker(timeout, cooldown time.Duration) *HeavyChecker {
	return &HeavyChecker{
		timeout:     timeout,
		cooldown:    cooldown,
		cooldownMap: make(map[string]time.Time),
	}
}

// ShouldRun checks if heavy diagnostics should run based on cooldown
func (h *HeavyChecker) ShouldRun(target string) bool {
	h.cooldownMutex.RLock()
	defer h.cooldownMutex.RUnlock()

	lastRun, exists := h.cooldownMap[target]
	if !exists {
		return true
	}

	return time.Since(lastRun) > h.cooldown
}

// Check performs heavy diagnostics (traceroute or mtr)
func (h *HeavyChecker) Check(ctx context.Context, target, reason string) *model.TraceResult {
	h.cooldownMutex.Lock()
	h.cooldownMap[target] = time.Now()
	h.cooldownMutex.Unlock()

	result := &model.TraceResult{
		Triggered: true,
		Reason:    reason,
	}

	// Try mtr first, fallback to traceroute
	if h.commandExists("mtr") {
		result.Command = "mtr"
		output, err := h.runMTR(ctx, target)
		result.RawOutput = output
		if err != nil {
			result.Error = err.Error()
		} else {
			result.ParsedHops = h.parseMTROutput(output)
		}
	} else if h.commandExists("traceroute") {
		result.Command = "traceroute"
		output, err := h.runTraceroute(ctx, target)
		result.RawOutput = output
		if err != nil {
			result.Error = err.Error()
		} else {
			result.ParsedHops = h.parseTracerouteOutput(output)
		}
	} else {
		result.Error = "neither mtr nor traceroute available"
	}

	return result
}

// runMTR executes mtr command
func (h *HeavyChecker) runMTR(ctx context.Context, target string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	start := time.Now()
	cmd := exec.CommandContext(ctx, "mtr", "-r", "-c", "3", "-n", target)

	output, err := cmd.Output()
	duration := time.Since(start)

	if err != nil {
		return "", fmt.Errorf("mtr failed: %w", err)
	}

	outputStr := string(output)
	if len(outputStr) > maxOutputSize {
		outputStr = outputStr[:maxOutputSize] + "\n[truncated]"
	}

	// Store duration (not in model.TraceResult currently, but good to track)
	_ = duration

	return outputStr, nil
}

// runTraceroute executes traceroute command
func (h *HeavyChecker) runTraceroute(ctx context.Context, target string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	start := time.Now()
	cmd := exec.CommandContext(ctx, "traceroute", "-n", "-m", "15", target)

	output, err := cmd.Output()
	duration := time.Since(start)

	if err != nil {
		return "", fmt.Errorf("traceroute failed: %w", err)
	}

	outputStr := string(output)
	if len(outputStr) > maxOutputSize {
		outputStr = outputStr[:maxOutputSize] + "\n[truncated]"
	}

	_ = duration

	return outputStr, nil
}

// commandExists checks if a command is available
func (h *HeavyChecker) commandExists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

// parseMTROutput parses mtr output to extract hop IPs
func (h *HeavyChecker) parseMTROutput(output string) []string {
	var hops []string
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// MTR output format: "HOST: ... Loss% ... Avg"
		// We want to extract IPs
		fields := strings.Fields(line)
		if len(fields) > 1 {
			// Simple heuristic: look for IP-like strings
			for _, field := range fields {
				if strings.Contains(field, ".") || strings.Contains(field, ":") {
					// Looks like an IP
					if !strings.HasPrefix(field, "HOST:") {
						hops = append(hops, field)
						break
					}
				}
			}
		}
	}

	return hops
}

// parseTracerouteOutput parses traceroute output to extract hop IPs
func (h *HeavyChecker) parseTracerouteOutput(output string) []string {
	var hops []string
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Traceroute format: " 1  192.168.1.1  1.234 ms ..."
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			// Second field is usually the IP
			ip := fields[1]
			if strings.Contains(ip, ".") || strings.Contains(ip, ":") {
				hops = append(hops, ip)
			}
		}
	}

	return hops
}
