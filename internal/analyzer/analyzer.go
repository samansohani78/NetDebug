package analyzer

import (
	"strings"

	"github.com/ssohani/netdebug/pkg/model"
)

// Analyzer performs root cause analysis on check results
type Analyzer struct{}

// NewAnalyzer creates a new analyzer
func NewAnalyzer() *Analyzer {
	return &Analyzer{}
}

// Analyze performs analysis on a check result
func (a *Analyzer) Analyze(result *model.CheckResult) model.Analysis {
	analysis := model.Analysis{
		Severity: model.SeverityOK,
		Errors:   []model.ErrorCategory{},
	}

	// Collect all error categories
	errorCounts := make(map[model.ErrorCategory]int)

	// Analyze DNS results
	dnsOK := false
	dnsFailedDefault := false
	dnsFailedExplicit := false

	for _, dns := range result.DNS {
		if dns.Error == "" {
			dnsOK = true
		} else {
			if dns.Resolver == "default" {
				dnsFailedDefault = true
			} else {
				dnsFailedExplicit = true
			}
			if dns.ErrorCategory != model.ErrorNone {
				errorCounts[dns.ErrorCategory]++
			}
		}
	}

	// Analyze TCP results
	tcpOK := false
	tcpFailed := false
	for _, tcp := range result.TCP {
		if tcp.Connected {
			tcpOK = true
		} else {
			tcpFailed = true
			if tcp.ErrorCategory != model.ErrorNone {
				errorCounts[tcp.ErrorCategory]++
			}
		}
	}

	// Analyze HTTP results
	httpOK := false
	httpFailed := false
	if result.HTTP != nil {
		if result.HTTP.Error == "" {
			httpOK = true
		} else {
			httpFailed = true
			if result.HTTP.ErrorCategory != model.ErrorNone {
				errorCounts[result.HTTP.ErrorCategory]++
			}
		}
	}

	// Convert error counts to unique error list
	for errCat := range errorCounts {
		analysis.Errors = append(analysis.Errors, errCat)
	}

	// Determine severity
	if len(analysis.Errors) == 0 {
		analysis.Severity = model.SeverityOK
	} else if tcpOK || httpOK {
		analysis.Severity = model.SeverityDegraded
	} else {
		analysis.Severity = model.SeverityFail
	}

	// Apply heuristics for root cause
	analysis.RootCause, analysis.Recommendation = a.inferRootCause(
		result,
		dnsOK, dnsFailedDefault, dnsFailedExplicit,
		tcpOK, tcpFailed,
		httpOK, httpFailed,
	)

	return analysis
}

// inferRootCause applies heuristics to determine the likely root cause
func (a *Analyzer) inferRootCause(
	result *model.CheckResult,
	dnsOK, dnsFailedDefault, dnsFailedExplicit bool,
	tcpOK, tcpFailed bool,
	httpOK, httpFailed bool,
) (string, string) {

	// Heuristic 1: DNS fails with default resolver but works with explicit
	if dnsFailedDefault && dnsOK {
		return "DNS resolution failed with default resolver (likely CoreDNS/kube-dns issue)",
			"Check CoreDNS logs and configuration in the cluster"
	}

	// Heuristic 2: All DNS failed
	if !dnsOK && result.TargetType == "domain" {
		return "Complete DNS resolution failure across all resolvers",
			"Check network connectivity and DNS server availability"
	}

	// Heuristic 3: DNS OK but TCP fails
	if dnsOK && tcpFailed && !tcpOK {
		// Check error types
		hasTimeout := false
		hasRefused := false
		hasNoRoute := false

		for _, tcp := range result.TCP {
			switch tcp.ErrorCategory {
			case model.ErrorTCPTimeout:
				hasTimeout = true
			case model.ErrorTCPRefused:
				hasRefused = true
			case model.ErrorNoRoute, model.ErrorNetworkUnreachable:
				hasNoRoute = true
			}
		}

		if hasTimeout {
			return "DNS resolution succeeded but TCP connection timed out (likely firewall/NetworkPolicy issue)",
				"Check NetworkPolicies, firewall rules, and ensure target service is running"
		}
		if hasRefused {
			return "TCP connection refused (service not listening on port)",
				"Verify service is running and listening on the specified port"
		}
		if hasNoRoute {
			return "No route to host (routing/CNI issue)",
				"Check routing tables, CNI configuration, and node network connectivity"
		}

		return "TCP connectivity failed after successful DNS resolution",
			"Investigate network path, firewalls, and service availability"
	}

	// Heuristic 4: TCP OK but HTTP fails
	if tcpOK && httpFailed {
		if result.HTTP != nil {
			if result.HTTP.TLSError {
				return "TLS handshake failed (certificate or TLS configuration issue)",
					"Check TLS certificates, validity, and cipher suite compatibility"
			}
			if result.HTTP.ErrorCategory == model.ErrorHTTPBadStatus {
				return "HTTP request succeeded but returned unexpected status code",
					"Check application health and expected response codes"
			}
			if result.HTTP.ErrorCategory == model.ErrorHTTPTimeout {
				return "HTTP request timed out (application slow/hung)",
					"Check application performance, resource limits, and readiness"
			}
		}

		return "TCP connection succeeded but HTTP check failed",
			"Investigate application layer: ingress, service mesh, or application itself"
	}

	// Heuristic 5: Everything works
	if (dnsOK || result.TargetType == "ip") && tcpOK && (httpOK || result.HTTP == nil) {
		return "All checks passed",
			"No action required"
	}

	// Heuristic 6: Partial failures (degraded)
	if tcpOK || httpOK {
		return "Partial connectivity (some checks passed, some failed)",
			"Review failed checks for specific issues"
	}

	// Default case
	return "Multiple failures detected",
		"Perform comprehensive network diagnostics"
}

// ShouldTriggerHeavyChecks determines if heavy diagnostics should be triggered
func (a *Analyzer) ShouldTriggerHeavyChecks(
	consecutiveFailures int,
	failureThreshold int,
	avgLatencyMs float64,
	latencyThreshold int,
) (bool, string) {

	if consecutiveFailures >= failureThreshold {
		return true, "consecutive_failures_threshold_exceeded"
	}

	if avgLatencyMs > float64(latencyThreshold) {
		return true, "latency_threshold_exceeded"
	}

	return false, ""
}
