package config

import (
	"os"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				Global: GlobalConfig{
					Interval:    60 * time.Second,
					Concurrency: 10,
					Timeout: TimeoutConfig{
						DNS:   2 * time.Second,
						TCP:   3 * time.Second,
						HTTP:  5 * time.Second,
						Trace: 15 * time.Second,
					},
					DNS: DNSConfig{
						DefaultMode: "resolv_conf",
					},
				},
				Targets: []TargetConfig{
					{
						Name:  "test",
						Type:  "domain",
						Value: "example.com",
						Ports: []int{80},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "interval too low",
			config: &Config{
				Global: GlobalConfig{
					Interval:    500 * time.Millisecond,
					Concurrency: 10,
					Timeout: TimeoutConfig{
						DNS:   2 * time.Second,
						TCP:   3 * time.Second,
						HTTP:  5 * time.Second,
						Trace: 15 * time.Second,
					},
					DNS: DNSConfig{
						DefaultMode: "resolv_conf",
					},
				},
				Targets: []TargetConfig{
					{
						Name:  "test",
						Type:  "domain",
						Value: "example.com",
						Ports: []int{80},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "no targets",
			config: &Config{
				Global: GlobalConfig{
					Interval:    60 * time.Second,
					Concurrency: 10,
					Timeout: TimeoutConfig{
						DNS:   2 * time.Second,
						TCP:   3 * time.Second,
						HTTP:  5 * time.Second,
						Trace: 15 * time.Second,
					},
					DNS: DNSConfig{
						DefaultMode: "resolv_conf",
					},
				},
				Targets: []TargetConfig{},
			},
			wantErr: true,
		},
		{
			name: "invalid target type",
			config: &Config{
				Global: GlobalConfig{
					Interval:    60 * time.Second,
					Concurrency: 10,
					Timeout: TimeoutConfig{
						DNS:   2 * time.Second,
						TCP:   3 * time.Second,
						HTTP:  5 * time.Second,
						Trace: 15 * time.Second,
					},
					DNS: DNSConfig{
						DefaultMode: "resolv_conf",
					},
				},
				Targets: []TargetConfig{
					{
						Name:  "test",
						Type:  "invalid",
						Value: "example.com",
						Ports: []int{80},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "duplicate target names",
			config: &Config{
				Global: GlobalConfig{
					Interval:    60 * time.Second,
					Concurrency: 10,
					Timeout: TimeoutConfig{
						DNS:   2 * time.Second,
						TCP:   3 * time.Second,
						HTTP:  5 * time.Second,
						Trace: 15 * time.Second,
					},
					DNS: DNSConfig{
						DefaultMode: "resolv_conf",
					},
				},
				Targets: []TargetConfig{
					{
						Name:  "test",
						Type:  "domain",
						Value: "example.com",
						Ports: []int{80},
					},
					{
						Name:  "test",
						Type:  "domain",
						Value: "example.org",
						Ports: []int{80},
					},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	// Create a temporary config file
	tmpfile, err := os.CreateTemp("", "config-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	configContent := `
global:
  interval: 60s
  concurrency: 10
  timeout:
    dns: 2s
    tcp: 3s
    http: 5s
    trace: 15s
  dns:
    default_mode: resolv_conf
    query_types: ["A"]
    prefer_ipv4: true
  http:
    method: GET
    follow_redirects: false
  output:
    log_json: true
targets:
  - name: test
    type: domain
    value: example.com
    ports: [80]
`

	if _, err := tmpfile.Write([]byte(configContent)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(tmpfile.Name())
	if err != nil {
		t.Fatalf("Load() failed: %v", err)
	}

	if cfg.Global.Interval != 60*time.Second {
		t.Errorf("Expected interval 60s, got %v", cfg.Global.Interval)
	}

	if len(cfg.Targets) != 1 {
		t.Errorf("Expected 1 target, got %d", len(cfg.Targets))
	}

	if cfg.Targets[0].Name != "test" {
		t.Errorf("Expected target name 'test', got '%s'", cfg.Targets[0].Name)
	}
}
