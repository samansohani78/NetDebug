package metrics

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/ssohani/netdebug/pkg/model"
)

// Metrics holds all Prometheus metrics
type Metrics struct {
	checkSuccess       *prometheus.GaugeVec
	checkDuration      *prometheus.HistogramVec
	failTotal          *prometheus.CounterVec
	lastSuccessTime    *prometheus.GaugeVec
}

// NewMetrics creates and registers all Prometheus metrics
func NewMetrics() *Metrics {
	return &Metrics{
		checkSuccess: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "netdebug_check_success",
				Help: "Whether the check succeeded (1) or failed (0)",
			},
			[]string{"target", "check"},
		),
		checkDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "netdebug_check_duration_seconds",
				Help:    "Duration of the check in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"target", "check"},
		),
		failTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Name: "netdebug_fail_total",
				Help: "Total number of check failures",
			},
			[]string{"target", "check", "reason"},
		),
		lastSuccessTime: promauto.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "netdebug_last_success_timestamp",
				Help: "Timestamp of the last successful check",
			},
			[]string{"target"},
		),
	}
}

// RecordResult records metrics for a check result
func (m *Metrics) RecordResult(result *model.CheckResult) {
	target := result.TargetName

	// Overall success/failure
	overallSuccess := 1.0
	if result.Analysis.Severity == model.SeverityFail {
		overallSuccess = 0.0
	}
	m.checkSuccess.WithLabelValues(target, "overall").Set(overallSuccess)

	// DNS checks
	dnsSuccess := 1.0
	for _, dns := range result.DNS {
		if dns.Error != "" {
			dnsSuccess = 0.0
			m.failTotal.WithLabelValues(target, "dns", string(dns.ErrorCategory)).Inc()
		}
		m.checkDuration.WithLabelValues(target, "dns").Observe(dns.Latency.Seconds())
	}
	m.checkSuccess.WithLabelValues(target, "dns").Set(dnsSuccess)

	// TCP checks
	tcpSuccess := 1.0
	for _, tcp := range result.TCP {
		if !tcp.Connected {
			tcpSuccess = 0.0
			m.failTotal.WithLabelValues(target, "tcp", string(tcp.ErrorCategory)).Inc()
		}
		m.checkDuration.WithLabelValues(target, "tcp").Observe(tcp.Latency.Seconds())
	}
	if len(result.TCP) > 0 {
		m.checkSuccess.WithLabelValues(target, "tcp").Set(tcpSuccess)
	}

	// HTTP checks
	if result.HTTP != nil {
		httpSuccess := 1.0
		if result.HTTP.Error != "" {
			httpSuccess = 0.0
			m.failTotal.WithLabelValues(target, "http", string(result.HTTP.ErrorCategory)).Inc()
		}
		m.checkSuccess.WithLabelValues(target, "http").Set(httpSuccess)
		m.checkDuration.WithLabelValues(target, "http").Observe(result.HTTP.Duration.Seconds())
	}

	// Update last success time
	if result.Analysis.Severity == model.SeverityOK {
		m.lastSuccessTime.WithLabelValues(target).Set(float64(result.Timestamp.Unix()))
	}

	// Record total duration
	m.checkDuration.WithLabelValues(target, "total").Observe(result.TotalDuration.Seconds())
}
