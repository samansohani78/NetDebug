package checks

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/ssohani/netdebug/internal/config"
	"github.com/ssohani/netdebug/pkg/model"
)

// DNSChecker performs DNS resolution checks
type DNSChecker struct {
	config  *config.DNSConfig
	timeout time.Duration
}

// NewDNSChecker creates a new DNS checker
func NewDNSChecker(cfg *config.DNSConfig, timeout time.Duration) *DNSChecker {
	return &DNSChecker{
		config:  cfg,
		timeout: timeout,
	}
}

// Check performs DNS resolution for the given domain
func (d *DNSChecker) Check(ctx context.Context, domain string) ([]model.DNSResult, []string, error) {
	var results []model.DNSResult
	var resolvedIPs []string
	seenIPs := make(map[string]bool)

	// Build resolver list
	resolvers := d.buildResolverList()

	for _, resolverAddr := range resolvers {
		for _, qtype := range d.config.QueryTypes {
			result := d.queryResolver(ctx, domain, resolverAddr, qtype)
			results = append(results, result)

			// Collect unique IPs
			if result.Error == "" {
				for _, ip := range result.Answers {
					if !seenIPs[ip] {
						seenIPs[ip] = true
						resolvedIPs = append(resolvedIPs, ip)
					}
				}
			}
		}

		// If we got results, break (unless it's fallback scenario)
		if len(resolvedIPs) > 0 {
			break
		}
	}

	// Apply IPv4 preference if configured
	if d.config.PreferIPv4 && len(resolvedIPs) > 0 {
		resolvedIPs = d.preferIPv4(resolvedIPs)
	}

	if len(resolvedIPs) == 0 {
		return results, nil, fmt.Errorf("DNS resolution failed for all resolvers")
	}

	return results, resolvedIPs, nil
}

// buildResolverList constructs the list of resolvers to try
func (d *DNSChecker) buildResolverList() []string {
	var resolvers []string

	if d.config.DefaultMode == "resolv_conf" {
		resolvers = append(resolvers, "default")
	}

	if d.config.DefaultMode == "explicit" {
		resolvers = append(resolvers, d.config.ExplicitResolvers...)
	}

	// Add fallback resolvers
	resolvers = append(resolvers, d.config.FallbackResolvers...)

	return resolvers
}

// queryResolver performs a DNS query using the specified resolver
func (d *DNSChecker) queryResolver(ctx context.Context, domain, resolverAddr, qtype string) model.DNSResult {
	start := time.Now()

	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	result := model.DNSResult{
		Resolver:  resolverAddr,
		QueryType: qtype,
		Answers:   []string{},
	}

	var resolver *net.Resolver
	if resolverAddr == "default" {
		resolver = net.DefaultResolver
	} else {
		resolver = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				dialer := net.Dialer{Timeout: d.timeout}
				return dialer.DialContext(ctx, network, resolverAddr)
			},
		}
	}

	var ips []string
	var err error

	switch qtype {
	case "A":
		ips, err = resolver.LookupHost(ctx, domain)
		// Filter to IPv4 only
		ips = filterIPv4(ips)
	case "AAAA":
		allIPs, lookupErr := resolver.LookupHost(ctx, domain)
		err = lookupErr
		// Filter to IPv6 only
		ips = filterIPv6(allIPs)
	default:
		ips, err = resolver.LookupHost(ctx, domain)
	}

	result.Latency = time.Since(start)

	if err != nil {
		result.Error = err.Error()
		result.ErrorCategory = classifyDNSError(err)
	} else {
		result.Answers = ips
	}

	return result
}

// preferIPv4 returns IPv4 addresses first
func (d *DNSChecker) preferIPv4(ips []string) []string {
	var ipv4, ipv6 []string
	for _, ip := range ips {
		if strings.Contains(ip, ":") {
			ipv6 = append(ipv6, ip)
		} else {
			ipv4 = append(ipv4, ip)
		}
	}
	return append(ipv4, ipv6...)
}

// filterIPv4 returns only IPv4 addresses
func filterIPv4(ips []string) []string {
	var result []string
	for _, ip := range ips {
		if !strings.Contains(ip, ":") {
			result = append(result, ip)
		}
	}
	return result
}

// filterIPv6 returns only IPv6 addresses
func filterIPv6(ips []string) []string {
	var result []string
	for _, ip := range ips {
		if strings.Contains(ip, ":") {
			result = append(result, ip)
		}
	}
	return result
}

// classifyDNSError categorizes DNS errors
func classifyDNSError(err error) model.ErrorCategory {
	if err == nil {
		return model.ErrorNone
	}

	errStr := strings.ToLower(err.Error())

	if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "deadline exceeded") {
		return model.ErrorDNSFailure
	}
	if strings.Contains(errStr, "no such host") || strings.Contains(errStr, "nxdomain") {
		return model.ErrorDNSFailure
	}
	if strings.Contains(errStr, "servfail") {
		return model.ErrorDNSFailure
	}
	if strings.Contains(errStr, "refused") {
		return model.ErrorDNSFailure
	}

	return model.ErrorDNSFailure
}
