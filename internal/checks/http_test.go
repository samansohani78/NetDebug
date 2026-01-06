package checks

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ssohani/netdebug/internal/config"
	"github.com/ssohani/netdebug/pkg/model"
)

func TestHTTPChecker_Check(t *testing.T) {
	tests := []struct {
		name           string
		serverStatus   int
		serverResponse string
		expectedStatus []int
		wantError      bool
		wantCategory   model.ErrorCategory
	}{
		{
			name:           "successful request",
			serverStatus:   200,
			serverResponse: "OK",
			expectedStatus: []int{200},
			wantError:      false,
			wantCategory:   model.ErrorNone,
		},
		{
			name:           "unexpected status code",
			serverStatus:   500,
			serverResponse: "Internal Server Error",
			expectedStatus: []int{200},
			wantError:      true,
			wantCategory:   model.ErrorHTTPBadStatus,
		},
		{
			name:           "accepted status codes",
			serverStatus:   301,
			serverResponse: "Moved",
			expectedStatus: []int{200, 301, 302},
			wantError:      false,
			wantCategory:   model.ErrorNone,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test server
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.serverStatus)
				w.Write([]byte(tt.serverResponse))
			}))
			defer server.Close()

			// Create HTTP checker
			cfg := &config.HTTPConfig{
				Method:          "GET",
				FollowRedirects: false,
				UserAgent:       "test",
				Headers:         map[string]string{},
			}
			checker := NewHTTPChecker(cfg, 5*time.Second, false, 256)

			// Perform check
			ctx := context.Background()
			result := checker.Check(ctx, server.URL, tt.expectedStatus)

			// Verify results
			if (result.Error != "") != tt.wantError {
				t.Errorf("Check() error = %v, wantError %v", result.Error, tt.wantError)
			}

			if result.ErrorCategory != tt.wantCategory {
				t.Errorf("Check() errorCategory = %v, want %v", result.ErrorCategory, tt.wantCategory)
			}

			if result.StatusCode != tt.serverStatus {
				t.Errorf("Check() statusCode = %v, want %v", result.StatusCode, tt.serverStatus)
			}

			if result.Duration == 0 {
				t.Error("Check() duration should not be zero")
			}
		})
	}
}

func TestHTTPChecker_Timeout(t *testing.T) {
	// Create a server that delays response
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(200)
	}))
	defer server.Close()

	// Create HTTP checker with short timeout
	cfg := &config.HTTPConfig{
		Method:          "GET",
		FollowRedirects: false,
	}
	checker := NewHTTPChecker(cfg, 500*time.Millisecond, false, 256)

	ctx := context.Background()
	result := checker.Check(ctx, server.URL, []int{200})

	if result.Error == "" {
		t.Error("Expected timeout error, got nil")
	}

	if result.ErrorCategory != model.ErrorHTTPTimeout {
		t.Errorf("Expected ErrorHTTPTimeout, got %v", result.ErrorCategory)
	}
}
