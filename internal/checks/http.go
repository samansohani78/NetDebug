package checks

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/ssohani/netdebug/internal/config"
	"github.com/ssohani/netdebug/pkg/model"
)

// HTTPChecker performs HTTP/HTTPS checks
type HTTPChecker struct {
	client              *http.Client
	config              *config.HTTPConfig
	timeout             time.Duration
	includeBodySnippet  bool
	bodySnippetMaxBytes int
}

// NewHTTPChecker creates a new HTTP checker
func NewHTTPChecker(cfg *config.HTTPConfig, timeout time.Duration, includeBody bool, maxBytes int) *HTTPChecker {
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: false,
		},
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
		IdleConnTimeout:     30 * time.Second,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
	}

	if !cfg.FollowRedirects {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}

	return &HTTPChecker{
		client:              client,
		config:              cfg,
		timeout:             timeout,
		includeBodySnippet:  includeBody,
		bodySnippetMaxBytes: maxBytes,
	}
}

// Check performs an HTTP check
func (h *HTTPChecker) Check(ctx context.Context, url string, expectedStatus []int) *model.HTTPResult {
	start := time.Now()

	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()

	result := &model.HTTPResult{
		URL: url,
	}

	req, err := http.NewRequestWithContext(ctx, h.config.Method, url, nil)
	if err != nil {
		result.Error = err.Error()
		result.ErrorCategory = model.ErrorHTTPTimeout
		result.Duration = time.Since(start)
		return result
	}

	// Set headers
	if h.config.UserAgent != "" {
		req.Header.Set("User-Agent", h.config.UserAgent)
	}
	for key, value := range h.config.Headers {
		req.Header.Set(key, value)
	}

	resp, err := h.client.Do(req)
	result.Duration = time.Since(start)

	if err != nil {
		result.Error = err.Error()
		result.ErrorCategory = classifyHTTPError(err)
		if strings.Contains(err.Error(), "tls") || strings.Contains(err.Error(), "certificate") {
			result.TLSError = true
			result.ErrorCategory = model.ErrorTLSFailed
		}
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode

	// Read body snippet if configured
	if h.includeBodySnippet {
		snippet, _ := h.readBodySnippet(resp.Body)
		result.BodySnippet = snippet
	} else {
		// Drain body to enable connection reuse
		io.Copy(io.Discard, resp.Body)
	}

	// Check if status code is expected
	if !h.isExpectedStatus(resp.StatusCode, expectedStatus) {
		result.Error = fmt.Sprintf("unexpected status code: %d", resp.StatusCode)
		result.ErrorCategory = model.ErrorHTTPBadStatus
	}

	return result
}

// readBodySnippet reads a limited amount of the response body
func (h *HTTPChecker) readBodySnippet(body io.Reader) (string, error) {
	limited := io.LimitReader(body, int64(h.bodySnippetMaxBytes))
	data, err := io.ReadAll(limited)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// isExpectedStatus checks if the status code is in the expected list
func (h *HTTPChecker) isExpectedStatus(code int, expected []int) bool {
	for _, exp := range expected {
		if code == exp {
			return true
		}
	}
	return false
}

// classifyHTTPError categorizes HTTP errors
func classifyHTTPError(err error) model.ErrorCategory {
	if err == nil {
		return model.ErrorNone
	}

	errStr := strings.ToLower(err.Error())

	if strings.Contains(errStr, "timeout") || strings.Contains(errStr, "deadline exceeded") {
		return model.ErrorHTTPTimeout
	}
	if strings.Contains(errStr, "tls") || strings.Contains(errStr, "certificate") {
		return model.ErrorTLSFailed
	}
	if strings.Contains(errStr, "connection refused") {
		return model.ErrorTCPRefused
	}

	return model.ErrorHTTPTimeout
}
