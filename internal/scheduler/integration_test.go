//go:build integration
// +build integration

package scheduler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ssohani/netdebug/internal/config"
	"github.com/ssohani/netdebug/internal/metrics"
	"github.com/ssohani/netdebug/internal/store"
)

// Integration test demonstrating the full system workflow
func TestScheduler_Integration(t *testing.T) {
	// Create a test HTTP server
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))
	defer testServer.Close()

	// Create test configuration
	cfg := &config.Config{
		Global: config.GlobalConfig{
			Interval:    2 * time.Second,
			Jitter:      100 * time.Millisecond,
			Concurrency: 10,
			Timeout: config.TimeoutConfig{
				DNS:   1 * time.Second,
				TCP:   1 * time.Second,
				HTTP:  2 * time.Second,
				Trace: 5 * time.Second,
			},
			HeavyChecks: config.HeavyCheckConfig{
				Enabled: false, // Disable for this test
			},
			DNS: config.DNSConfig{
				DefaultMode:       "resolv_conf",
				ExplicitResolvers: []string{},
				FallbackResolvers: []string{"8.8.8.8:53"},
				QueryTypes:        []string{"A"},
				PreferIPv4:        true,
			},
			HTTP: config.HTTPConfig{
				Method:          "GET",
				FollowRedirects: false,
				UserAgent:       "test",
				Headers:         map[string]string{},
			},
			Output: config.OutputConfig{
				LogJSON:             true,
				IncludeBodySnippet:  false,
				BodySnippetMaxBytes: 256,
			},
		},
		Targets: []config.TargetConfig{
			{
				Name:  "test-server",
				Type:  "domain",
				Value: "localhost",
				Ports: []int{},
				HTTP: &config.TargetHTTPConfig{
					URL:            testServer.URL,
					ExpectedStatus: []int{200},
				},
			},
		},
	}

	// Create dependencies
	resultStore := store.NewResultStore(10)
	metricsCollector := metrics.NewMetrics()

	// Create scheduler
	scheduler := NewScheduler(cfg, resultStore, metricsCollector)

	// Run scheduler for a short time
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Run scheduler in background
	schedulerDone := make(chan error, 1)
	go func() {
		schedulerDone <- scheduler.Run(ctx)
	}()

	// Wait for at least one check cycle
	time.Sleep(3 * time.Second)

	// Cancel context to stop scheduler
	cancel()

	// Wait for scheduler to finish
	select {
	case err := <-schedulerDone:
		if err != nil && err != context.Canceled {
			t.Fatalf("Scheduler error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Scheduler did not stop gracefully")
	}

	// Verify results were stored
	result, exists := resultStore.GetLatest("test-server")
	if !exists {
		t.Fatal("No results found for test-server")
	}

	// Verify the check was successful
	if result.HTTP == nil {
		t.Fatal("HTTP check result is nil")
	}

	if result.HTTP.Error != "" {
		t.Errorf("HTTP check failed: %v", result.HTTP.Error)
	}

	if result.HTTP.StatusCode != 200 {
		t.Errorf("Expected status code 200, got %d", result.HTTP.StatusCode)
	}

	// Verify analysis was performed
	if result.Analysis.Severity == "" {
		t.Error("Analysis severity not set")
	}

	// Verify summary
	summary, exists := resultStore.GetSummary("test-server")
	if !exists {
		t.Fatal("Summary not found")
	}

	if summary.TotalChecks == 0 {
		t.Error("No checks recorded in summary")
	}

	t.Logf("Integration test passed:")
	t.Logf("  Total checks: %d", summary.TotalChecks)
	t.Logf("  Success rate: %.2f", summary.SuccessRate)
	t.Logf("  Severity: %s", summary.Severity)
	t.Logf("  Root cause: %s", result.Analysis.RootCause)
}

// Integration test for failure scenarios
func TestScheduler_FailureScenario(t *testing.T) {
	// Create test configuration with an unreachable target
	cfg := &config.Config{
		Global: config.GlobalConfig{
			Interval:    2 * time.Second,
			Jitter:      100 * time.Millisecond,
			Concurrency: 10,
			Timeout: config.TimeoutConfig{
				DNS:   500 * time.Millisecond,
				TCP:   500 * time.Millisecond,
				HTTP:  1 * time.Second,
				Trace: 5 * time.Second,
			},
			HeavyChecks: config.HeavyCheckConfig{
				Enabled: false,
			},
			DNS: config.DNSConfig{
				DefaultMode:       "resolv_conf",
				ExplicitResolvers: []string{},
				FallbackResolvers: []string{"8.8.8.8:53"},
				QueryTypes:        []string{"A"},
				PreferIPv4:        true,
			},
			HTTP: config.HTTPConfig{
				Method:          "GET",
				FollowRedirects: false,
			},
			Output: config.OutputConfig{
				LogJSON: true,
			},
		},
		Targets: []config.TargetConfig{
			{
				Name:  "unreachable",
				Type:  "ip",
				Value: "192.0.2.1", // TEST-NET-1, should be unreachable
				Ports: []int{12345},
			},
		},
	}

	// Create dependencies
	resultStore := store.NewResultStore(10)
	metricsCollector := metrics.NewMetrics()

	// Create scheduler
	scheduler := NewScheduler(cfg, resultStore, metricsCollector)

	// Run scheduler for a short time
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	// Run scheduler in background
	schedulerDone := make(chan error, 1)
	go func() {
		schedulerDone <- scheduler.Run(ctx)
	}()

	// Wait for check cycle
	time.Sleep(2 * time.Second)

	// Cancel context
	cancel()

	// Wait for scheduler to finish
	select {
	case <-schedulerDone:
	case <-time.After(2 * time.Second):
		t.Fatal("Scheduler did not stop gracefully")
	}

	// Verify failure was recorded
	result, exists := resultStore.GetLatest("unreachable")
	if !exists {
		t.Fatal("No results found for unreachable target")
	}

	// Should have TCP failures
	if len(result.TCP) == 0 {
		t.Fatal("No TCP results recorded")
	}

	tcpFailed := false
	for _, tcp := range result.TCP {
		if !tcp.Connected {
			tcpFailed = true
			break
		}
	}

	if !tcpFailed {
		t.Error("Expected TCP connection to fail")
	}

	// Analysis should detect failure
	if result.Analysis.Severity == "OK" {
		t.Error("Expected analysis to detect failure")
	}

	t.Logf("Failure test passed:")
	t.Logf("  Severity: %s", result.Analysis.Severity)
	t.Logf("  Root cause: %s", result.Analysis.RootCause)
	t.Logf("  Errors: %v", result.Analysis.Errors)
}
