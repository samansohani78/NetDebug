package scheduler

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/ssohani/netdebug/internal/analyzer"
	"github.com/ssohani/netdebug/internal/checks"
	"github.com/ssohani/netdebug/internal/config"
	"github.com/ssohani/netdebug/internal/metrics"
	"github.com/ssohani/netdebug/internal/store"
	"github.com/ssohani/netdebug/pkg/model"
)

// Scheduler orchestrates periodic network checks
type Scheduler struct {
	config       *config.Config
	store        *store.ResultStore
	metrics      *metrics.Metrics
	analyzer     *analyzer.Analyzer
	dnsChecker   *checks.DNSChecker
	tcpChecker   *checks.TCPChecker
	httpChecker  *checks.HTTPChecker
	heavyChecker *checks.HeavyChecker

	// Metadata from Downward API
	podName   string
	nodeName  string
	namespace string

	sem chan struct{} // Semaphore for concurrency control
}

// NewScheduler creates a new scheduler
func NewScheduler(cfg *config.Config, st *store.ResultStore, m *metrics.Metrics) *Scheduler {
	// Create checkers
	dnsChecker := checks.NewDNSChecker(&cfg.Global.DNS, cfg.Global.Timeout.DNS)
	tcpChecker := checks.NewTCPChecker(cfg.Global.Timeout.TCP)
	httpChecker := checks.NewHTTPChecker(
		&cfg.Global.HTTP,
		cfg.Global.Timeout.HTTP,
		cfg.Global.Output.IncludeBodySnippet,
		cfg.Global.Output.BodySnippetMaxBytes,
	)
	heavyChecker := checks.NewHeavyChecker(
		cfg.Global.Timeout.Trace,
		cfg.Global.HeavyChecks.Cooldown,
	)

	return &Scheduler{
		config:       cfg,
		store:        st,
		metrics:      m,
		analyzer:     analyzer.NewAnalyzer(),
		dnsChecker:   dnsChecker,
		tcpChecker:   tcpChecker,
		httpChecker:  httpChecker,
		heavyChecker: heavyChecker,
		podName:      os.Getenv("POD_NAME"),
		nodeName:     os.Getenv("NODE_NAME"),
		namespace:    os.Getenv("POD_NAMESPACE"),
		sem:          make(chan struct{}, cfg.Global.Concurrency),
	}
}

// Run starts the scheduler loop
func (s *Scheduler) Run(ctx context.Context) error {
	log.Printf("Starting scheduler (interval=%s, jitter=%s, concurrency=%d)",
		s.config.Global.Interval, s.config.Global.Jitter, s.config.Global.Concurrency)

	ticker := time.NewTicker(s.config.Global.Interval)
	defer ticker.Stop()

	// Run once immediately
	s.runCycle(ctx)

	for {
		select {
		case <-ctx.Done():
			log.Println("Scheduler stopping...")
			return ctx.Err()
		case <-ticker.C:
			s.runCycle(ctx)
		}
	}
}

// runCycle executes one check cycle for all targets
func (s *Scheduler) runCycle(ctx context.Context) {
	log.Printf("Starting check cycle for %d targets", len(s.config.Targets))

	for _, target := range s.config.Targets {
		// Apply jitter
		if s.config.Global.Jitter > 0 {
			jitter := time.Duration(rand.Int63n(int64(s.config.Global.Jitter)))
			time.Sleep(jitter)
		}

		// Acquire semaphore
		select {
		case s.sem <- struct{}{}:
			go func(t config.TargetConfig) {
				defer func() { <-s.sem }()
				s.checkTarget(ctx, t)
			}(target)
		case <-ctx.Done():
			return
		}
	}
}

// checkTarget performs all checks for a single target
func (s *Scheduler) checkTarget(ctx context.Context, target config.TargetConfig) {
	start := time.Now()

	result := model.CheckResult{
		TargetName:  target.Name,
		TargetType:  target.Type,
		TargetValue: target.Value,
		Timestamp:   start,
		PodName:     s.podName,
		NodeName:    s.nodeName,
		Namespace:   s.namespace,
	}

	var resolvedIPs []string

	// DNS resolution for domains
	if target.Type == "domain" {
		dnsResults, ips, err := s.dnsChecker.Check(ctx, target.Value)
		result.DNS = dnsResults
		if err == nil && len(ips) > 0 {
			resolvedIPs = ips
		}
	} else {
		// For IPs, use the value directly
		resolvedIPs = []string{target.Value}
	}

	// TCP checks
	if len(resolvedIPs) > 0 && len(target.Ports) > 0 {
		result.TCP = s.tcpChecker.Check(ctx, resolvedIPs, target.Ports)
	}

	// HTTP check
	if target.HTTP != nil {
		result.HTTP = s.httpChecker.Check(ctx, target.HTTP.URL, target.HTTP.ExpectedStatus)
	}

	// Analyze results
	result.Analysis = s.analyzer.Analyze(&result)

	// Check if heavy diagnostics should be triggered
	if s.config.Global.HeavyChecks.Enabled {
		consecutiveFails := s.store.GetConsecutiveFailures(target.Name)
		p95Latency := s.store.GetP95Latency(target.Name)

		shouldTrigger, reason := s.analyzer.ShouldTriggerHeavyChecks(
			consecutiveFails,
			s.config.Global.HeavyChecks.Trigger.ConsecutiveFailures,
			p95Latency,
			s.config.Global.HeavyChecks.Trigger.LatencyP95MsThreshold,
		)

		if shouldTrigger && s.heavyChecker.ShouldRun(target.Name) {
			// Determine target for trace
			traceTarget := target.Value
			if len(resolvedIPs) > 0 {
				traceTarget = resolvedIPs[0]
			}

			result.Trace = s.heavyChecker.Check(ctx, traceTarget, reason)
		}
	}

	result.TotalDuration = time.Since(start)

	// Store result
	s.store.Store(result)

	// Record metrics
	s.metrics.RecordResult(&result)

	// Log result
	s.logResult(&result)
}

// logResult logs the check result as structured JSON
func (s *Scheduler) logResult(result *model.CheckResult) {
	if s.config.Global.Output.LogJSON {
		data, err := json.Marshal(result)
		if err != nil {
			log.Printf("Error marshaling result: %v", err)
			return
		}
		log.Println(string(data))
	} else {
		log.Printf("Target: %s, Severity: %s, RootCause: %s",
			result.TargetName, result.Analysis.Severity, result.Analysis.RootCause)
	}
}
