package analyzer

import (
	"testing"
	"time"

	"github.com/ssohani/netdebug/pkg/model"
)

func TestAnalyzer_Analyze(t *testing.T) {
	tests := []struct {
		name             string
		result           *model.CheckResult
		wantSeverity     model.Severity
		wantRootContains string
	}{
		{
			name: "all checks pass",
			result: &model.CheckResult{
				TargetType: "domain",
				DNS: []model.DNSResult{
					{Resolver: "default", Answers: []string{"1.2.3.4"}},
				},
				TCP: []model.TCPResult{
					{IP: "1.2.3.4", Port: 80, Connected: true},
				},
				HTTP: &model.HTTPResult{
					StatusCode: 200,
				},
			},
			wantSeverity:     model.SeverityOK,
			wantRootContains: "All checks passed",
		},
		{
			name: "DNS fails with default, succeeds with fallback",
			result: &model.CheckResult{
				TargetType: "domain",
				DNS: []model.DNSResult{
					{Resolver: "default", Error: "timeout", ErrorCategory: model.ErrorDNSFailure},
					{Resolver: "8.8.8.8:53", Answers: []string{"1.2.3.4"}},
				},
				TCP: []model.TCPResult{
					{IP: "1.2.3.4", Port: 80, Connected: true},
				},
			},
			wantSeverity:     model.SeverityDegraded,
			wantRootContains: "CoreDNS",
		},
		{
			name: "DNS OK but TCP timeout",
			result: &model.CheckResult{
				TargetType: "domain",
				DNS: []model.DNSResult{
					{Resolver: "default", Answers: []string{"1.2.3.4"}},
				},
				TCP: []model.TCPResult{
					{IP: "1.2.3.4", Port: 80, Connected: false, Error: "timeout", ErrorCategory: model.ErrorTCPTimeout},
				},
			},
			wantSeverity:     model.SeverityFail,
			wantRootContains: "firewall",
		},
		{
			name: "DNS OK but TCP refused",
			result: &model.CheckResult{
				TargetType: "domain",
				DNS: []model.DNSResult{
					{Resolver: "default", Answers: []string{"1.2.3.4"}},
				},
				TCP: []model.TCPResult{
					{IP: "1.2.3.4", Port: 80, Connected: false, Error: "refused", ErrorCategory: model.ErrorTCPRefused},
				},
			},
			wantSeverity:     model.SeverityFail,
			wantRootContains: "not listening",
		},
		{
			name: "TCP OK but HTTP fails with TLS error",
			result: &model.CheckResult{
				TargetType: "domain",
				DNS: []model.DNSResult{
					{Resolver: "default", Answers: []string{"1.2.3.4"}},
				},
				TCP: []model.TCPResult{
					{IP: "1.2.3.4", Port: 443, Connected: true},
				},
				HTTP: &model.HTTPResult{
					Error:         "TLS handshake failed",
					ErrorCategory: model.ErrorTLSFailed,
					TLSError:      true,
				},
			},
			wantSeverity:     model.SeverityDegraded,
			wantRootContains: "TLS",
		},
		{
			name: "TCP OK but HTTP bad status",
			result: &model.CheckResult{
				TargetType: "domain",
				DNS: []model.DNSResult{
					{Resolver: "default", Answers: []string{"1.2.3.4"}},
				},
				TCP: []model.TCPResult{
					{IP: "1.2.3.4", Port: 80, Connected: true},
				},
				HTTP: &model.HTTPResult{
					StatusCode:    500,
					Error:         "unexpected status code: 500",
					ErrorCategory: model.ErrorHTTPBadStatus,
				},
			},
			wantSeverity:     model.SeverityDegraded,
			wantRootContains: "unexpected status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := NewAnalyzer()
			analysis := a.Analyze(tt.result)

			if analysis.Severity != tt.wantSeverity {
				t.Errorf("Analyze() severity = %v, want %v", analysis.Severity, tt.wantSeverity)
			}

			if tt.wantRootContains != "" {
				if !contains(analysis.RootCause, tt.wantRootContains) {
					t.Errorf("Analyze() rootCause = %v, want to contain %v", analysis.RootCause, tt.wantRootContains)
				}
			}
		})
	}
}

func TestAnalyzer_ShouldTriggerHeavyChecks(t *testing.T) {
	tests := []struct {
		name                string
		consecutiveFailures int
		failureThreshold    int
		avgLatencyMs        float64
		latencyThreshold    int
		wantTrigger         bool
		wantReason          string
	}{
		{
			name:                "consecutive failures threshold exceeded",
			consecutiveFailures: 5,
			failureThreshold:    3,
			avgLatencyMs:        100,
			latencyThreshold:    1000,
			wantTrigger:         true,
			wantReason:          "consecutive_failures_threshold_exceeded",
		},
		{
			name:                "latency threshold exceeded",
			consecutiveFailures: 1,
			failureThreshold:    3,
			avgLatencyMs:        2000,
			latencyThreshold:    1500,
			wantTrigger:         true,
			wantReason:          "latency_threshold_exceeded",
		},
		{
			name:                "no trigger",
			consecutiveFailures: 1,
			failureThreshold:    3,
			avgLatencyMs:        100,
			latencyThreshold:    1000,
			wantTrigger:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := NewAnalyzer()
			trigger, reason := a.ShouldTriggerHeavyChecks(
				tt.consecutiveFailures,
				tt.failureThreshold,
				tt.avgLatencyMs,
				tt.latencyThreshold,
			)

			if trigger != tt.wantTrigger {
				t.Errorf("ShouldTriggerHeavyChecks() trigger = %v, want %v", trigger, tt.wantTrigger)
			}

			if tt.wantTrigger && reason != tt.wantReason {
				t.Errorf("ShouldTriggerHeavyChecks() reason = %v, want %v", reason, tt.wantReason)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) &&
		(s[:len(substr)] == substr || s[len(s)-len(substr):] == substr ||
		findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
