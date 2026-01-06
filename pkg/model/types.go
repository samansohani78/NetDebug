package model

import (
	"time"
)

// Severity levels for check results
type Severity string

const (
	SeverityOK       Severity = "OK"
	SeverityDegraded Severity = "DEGRADED"
	SeverityFail     Severity = "FAIL"
)

// ErrorCategory classifications
type ErrorCategory string

const (
	ErrorNone                  ErrorCategory = "NONE"
	ErrorDNSFailure            ErrorCategory = "DNS_FAILURE"
	ErrorDNSSlow               ErrorCategory = "DNS_SLOW"
	ErrorTCPTimeout            ErrorCategory = "TCP_TIMEOUT"
	ErrorTCPRefused            ErrorCategory = "TCP_REFUSED"
	ErrorHTTPTimeout           ErrorCategory = "HTTP_TIMEOUT"
	ErrorHTTPBadStatus         ErrorCategory = "HTTP_BAD_STATUS"
	ErrorTLSFailed             ErrorCategory = "TLS_FAILED"
	ErrorRouteChange           ErrorCategory = "ROUTE_CHANGE"
	ErrorPacketLossSuspected   ErrorCategory = "PACKET_LOSS_SUSPECTED"
	ErrorNetworkUnreachable    ErrorCategory = "NETWORK_UNREACHABLE"
	ErrorNoRoute               ErrorCategory = "NO_ROUTE"
)

// CheckType identifies the type of check performed
type CheckType string

const (
	CheckTypeDNS   CheckType = "dns"
	CheckTypeTCP   CheckType = "tcp"
	CheckTypeHTTP  CheckType = "http"
	CheckTypeICMP  CheckType = "icmp"
	CheckTypeTrace CheckType = "trace"
)

// DNSResult contains DNS resolution results
type DNSResult struct {
	Resolver    string          `json:"resolver"`
	QueryType   string          `json:"query_type"`
	Answers     []string        `json:"answers"`
	Latency     time.Duration   `json:"latency_ms"`
	Error       string          `json:"error,omitempty"`
	ErrorCategory ErrorCategory `json:"error_category,omitempty"`
}

// TCPResult contains TCP connectivity results
type TCPResult struct {
	IP            string          `json:"ip"`
	Port          int             `json:"port"`
	Connected     bool            `json:"connected"`
	Latency       time.Duration   `json:"latency_ms"`
	Error         string          `json:"error,omitempty"`
	ErrorCategory ErrorCategory   `json:"error_category,omitempty"`
}

// HTTPResult contains HTTP check results
type HTTPResult struct {
	URL           string          `json:"url"`
	StatusCode    int             `json:"status_code"`
	Duration      time.Duration   `json:"duration_ms"`
	BodySnippet   string          `json:"body_snippet,omitempty"`
	Error         string          `json:"error,omitempty"`
	ErrorCategory ErrorCategory   `json:"error_category,omitempty"`
	TLSError      bool            `json:"tls_error,omitempty"`
}

// ICMPResult contains ICMP ping results
type ICMPResult struct {
	IP            string          `json:"ip"`
	Success       bool            `json:"success"`
	RTT           time.Duration   `json:"rtt_ms,omitempty"`
	PacketLoss    float64         `json:"packet_loss,omitempty"`
	Error         string          `json:"error,omitempty"`
	Skipped       bool            `json:"skipped,omitempty"`
}

// TraceResult contains traceroute/mtr results
type TraceResult struct {
	Triggered     bool            `json:"triggered"`
	Reason        string          `json:"reason,omitempty"`
	Command       string          `json:"command,omitempty"`
	RawOutput     string          `json:"raw_output,omitempty"`
	ParsedHops    []string        `json:"parsed_hops,omitempty"`
	Duration      time.Duration   `json:"duration_ms,omitempty"`
	Error         string          `json:"error,omitempty"`
}

// Analysis contains the analyzed result summary
type Analysis struct {
	Severity      Severity        `json:"severity"`
	Errors        []ErrorCategory `json:"errors"`
	RootCause     string          `json:"root_cause,omitempty"`
	Recommendation string         `json:"recommendation,omitempty"`
}

// CheckResult contains the complete result of all checks for a target
type CheckResult struct {
	TargetName    string          `json:"target_name"`
	TargetType    string          `json:"target_type"`
	TargetValue   string          `json:"target_value"`
	Timestamp     time.Time       `json:"timestamp"`

	// Pod/Node metadata
	PodName       string          `json:"pod_name,omitempty"`
	NodeName      string          `json:"node_name,omitempty"`
	Namespace     string          `json:"namespace,omitempty"`

	// Check results
	DNS           []DNSResult     `json:"dns,omitempty"`
	TCP           []TCPResult     `json:"tcp,omitempty"`
	HTTP          *HTTPResult     `json:"http,omitempty"`
	ICMP          *ICMPResult     `json:"icmp,omitempty"`
	Trace         *TraceResult    `json:"trace,omitempty"`

	// Analysis
	Analysis      Analysis        `json:"analysis"`

	// Statistics
	TotalDuration time.Duration   `json:"total_duration_ms"`
}

// TargetSummary provides a summary of the last known state
type TargetSummary struct {
	Name          string        `json:"name"`
	Type          string        `json:"type"`
	Value         string        `json:"value"`
	LastCheck     time.Time     `json:"last_check"`
	LastSuccess   time.Time     `json:"last_success,omitempty"`
	Severity      Severity      `json:"severity"`
	ConsecutiveFails int        `json:"consecutive_fails"`
	TotalChecks   int           `json:"total_checks"`
	SuccessRate   float64       `json:"success_rate"`
}
