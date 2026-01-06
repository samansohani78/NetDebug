package store

import (
	"sync"
	"time"

	"github.com/ssohani/netdebug/pkg/model"
)

const (
	defaultMaxResults = 100 // Keep last 100 results per target
)

// ResultStore stores check results with a ring buffer
type ResultStore struct {
	mu           sync.RWMutex
	results      map[string]*targetResults // key: target name
	maxResults   int
}

// targetResults holds results and statistics for a single target
type targetResults struct {
	results          []model.CheckResult
	head             int // Next position to write
	size             int // Current size
	consecutiveFails int
	totalChecks      int
	successCount     int
	lastSuccess      time.Time
	latencies        []float64 // For P95 calculation
}

// NewResultStore creates a new result store
func NewResultStore(maxResults int) *ResultStore {
	if maxResults <= 0 {
		maxResults = defaultMaxResults
	}

	return &ResultStore{
		results:    make(map[string]*targetResults),
		maxResults: maxResults,
	}
}

// Store adds a check result
func (s *ResultStore) Store(result model.CheckResult) {
	s.mu.Lock()
	defer s.mu.Unlock()

	targetName := result.TargetName

	tr, exists := s.results[targetName]
	if !exists {
		tr = &targetResults{
			results:   make([]model.CheckResult, s.maxResults),
			latencies: make([]float64, 0, s.maxResults),
		}
		s.results[targetName] = tr
	}

	// Store result in ring buffer
	tr.results[tr.head] = result
	tr.head = (tr.head + 1) % s.maxResults
	if tr.size < s.maxResults {
		tr.size++
	}

	// Update statistics
	tr.totalChecks++

	if result.Analysis.Severity == model.SeverityOK {
		tr.consecutiveFails = 0
		tr.successCount++
		tr.lastSuccess = result.Timestamp
	} else if result.Analysis.Severity == model.SeverityFail {
		tr.consecutiveFails++
	}

	// Store latency for P95 calculation
	latencyMs := float64(result.TotalDuration) / float64(time.Millisecond)
	tr.latencies = append(tr.latencies, latencyMs)
	if len(tr.latencies) > s.maxResults {
		tr.latencies = tr.latencies[1:]
	}
}

// GetLatest returns the most recent result for a target
func (s *ResultStore) GetLatest(targetName string) (*model.CheckResult, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tr, exists := s.results[targetName]
	if !exists || tr.size == 0 {
		return nil, false
	}

	// Get the most recent result (head - 1)
	idx := (tr.head - 1 + s.maxResults) % s.maxResults
	result := tr.results[idx]
	return &result, true
}

// GetAll returns all results for a target (most recent first)
func (s *ResultStore) GetAll(targetName string) []model.CheckResult {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tr, exists := s.results[targetName]
	if !exists || tr.size == 0 {
		return nil
	}

	results := make([]model.CheckResult, tr.size)

	// Read from ring buffer, most recent first
	for i := 0; i < tr.size; i++ {
		idx := (tr.head - 1 - i + s.maxResults) % s.maxResults
		results[i] = tr.results[idx]
	}

	return results
}

// GetSummary returns a summary for a target
func (s *ResultStore) GetSummary(targetName string) (*model.TargetSummary, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tr, exists := s.results[targetName]
	if !exists || tr.size == 0 {
		return nil, false
	}

	// Get latest result
	idx := (tr.head - 1 + s.maxResults) % s.maxResults
	latest := tr.results[idx]

	successRate := 0.0
	if tr.totalChecks > 0 {
		successRate = float64(tr.successCount) / float64(tr.totalChecks)
	}

	summary := &model.TargetSummary{
		Name:             targetName,
		Type:             latest.TargetType,
		Value:            latest.TargetValue,
		LastCheck:        latest.Timestamp,
		LastSuccess:      tr.lastSuccess,
		Severity:         latest.Analysis.Severity,
		ConsecutiveFails: tr.consecutiveFails,
		TotalChecks:      tr.totalChecks,
		SuccessRate:      successRate,
	}

	return summary, true
}

// GetAllSummaries returns summaries for all targets
func (s *ResultStore) GetAllSummaries() []model.TargetSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()

	summaries := make([]model.TargetSummary, 0, len(s.results))

	for targetName := range s.results {
		s.mu.RUnlock()
		summary, exists := s.GetSummary(targetName)
		s.mu.RLock()

		if exists {
			summaries = append(summaries, *summary)
		}
	}

	return summaries
}

// GetConsecutiveFailures returns the number of consecutive failures
func (s *ResultStore) GetConsecutiveFailures(targetName string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tr, exists := s.results[targetName]
	if !exists {
		return 0
	}

	return tr.consecutiveFails
}

// GetP95Latency returns the P95 latency in milliseconds
func (s *ResultStore) GetP95Latency(targetName string) float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tr, exists := s.results[targetName]
	if !exists || len(tr.latencies) == 0 {
		return 0
	}

	// Simple P95 calculation
	latencies := make([]float64, len(tr.latencies))
	copy(latencies, tr.latencies)

	// Sort latencies
	for i := 0; i < len(latencies); i++ {
		for j := i + 1; j < len(latencies); j++ {
			if latencies[i] > latencies[j] {
				latencies[i], latencies[j] = latencies[j], latencies[i]
			}
		}
	}

	p95Index := int(float64(len(latencies)) * 0.95)
	if p95Index >= len(latencies) {
		p95Index = len(latencies) - 1
	}

	return latencies[p95Index]
}
