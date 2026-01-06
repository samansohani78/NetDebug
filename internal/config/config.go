package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the complete configuration
type Config struct {
	Global  GlobalConfig   `yaml:"global"`
	Targets []TargetConfig `yaml:"targets"`
}

// GlobalConfig contains global settings
type GlobalConfig struct {
	Interval    time.Duration `yaml:"interval"`
	Jitter      time.Duration `yaml:"jitter"`
	Concurrency int           `yaml:"concurrency"`

	Timeout     TimeoutConfig    `yaml:"timeout"`
	HeavyChecks HeavyCheckConfig `yaml:"heavy_checks"`
	DNS         DNSConfig        `yaml:"dns"`
	HTTP        HTTPConfig       `yaml:"http"`
	Output      OutputConfig     `yaml:"output"`
}

// TimeoutConfig contains timeout settings for different check types
type TimeoutConfig struct {
	DNS   time.Duration `yaml:"dns"`
	TCP   time.Duration `yaml:"tcp"`
	HTTP  time.Duration `yaml:"http"`
	Trace time.Duration `yaml:"trace"`
}

// HeavyCheckConfig controls when heavy diagnostics are triggered
type HeavyCheckConfig struct {
	Enabled  bool          `yaml:"enabled"`
	Trigger  TriggerConfig `yaml:"trigger"`
	Cooldown time.Duration `yaml:"cooldown"`
}

// TriggerConfig defines when to trigger heavy checks
type TriggerConfig struct {
	ConsecutiveFailures   int `yaml:"consecutive_failures"`
	LatencyP95MsThreshold int `yaml:"latency_p95_ms_threshold"`
}

// DNSConfig contains DNS resolution settings
type DNSConfig struct {
	DefaultMode       string   `yaml:"default_mode"` // "resolv_conf" or "explicit"
	ExplicitResolvers []string `yaml:"explicit_resolvers"`
	FallbackResolvers []string `yaml:"fallback_resolvers"`
	QueryTypes        []string `yaml:"query_types"`
	PreferIPv4        bool     `yaml:"prefer_ipv4"`
}

// HTTPConfig contains HTTP request settings
type HTTPConfig struct {
	Method          string            `yaml:"method"`
	FollowRedirects bool              `yaml:"follow_redirects"`
	UserAgent       string            `yaml:"user_agent"`
	Headers         map[string]string `yaml:"headers"`
}

// OutputConfig controls logging and output
type OutputConfig struct {
	LogLevel            string `yaml:"log_level"`
	LogJSON             bool   `yaml:"log_json"`
	IncludeBodySnippet  bool   `yaml:"include_body_snippet"`
	BodySnippetMaxBytes int    `yaml:"body_snippet_max_bytes"`
}

// TargetConfig represents a single target to monitor
type TargetConfig struct {
	Name  string            `yaml:"name"`
	Type  string            `yaml:"type"` // "domain" or "ip"
	Value string            `yaml:"value"`
	Ports []int             `yaml:"ports"`
	HTTP  *TargetHTTPConfig `yaml:"http,omitempty"`
}

// TargetHTTPConfig contains HTTP-specific target settings
type TargetHTTPConfig struct {
	URL            string `yaml:"url"`
	ExpectedStatus []int  `yaml:"expected_status"`
}

// Load reads and parses the configuration file
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return &cfg, nil
}

// Validate checks the configuration for errors
func (c *Config) Validate() error {
	// Validate global settings
	if c.Global.Interval < time.Second {
		return fmt.Errorf("interval must be at least 1 second")
	}
	if c.Global.Concurrency < 1 {
		return fmt.Errorf("concurrency must be at least 1")
	}
	if c.Global.Concurrency > 1000 {
		return fmt.Errorf("concurrency too high (max 1000)")
	}

	// Validate timeouts
	if c.Global.Timeout.DNS < 100*time.Millisecond {
		return fmt.Errorf("DNS timeout too low")
	}
	if c.Global.Timeout.TCP < 100*time.Millisecond {
		return fmt.Errorf("TCP timeout too low")
	}
	if c.Global.Timeout.HTTP < 100*time.Millisecond {
		return fmt.Errorf("HTTP timeout too low")
	}
	if c.Global.Timeout.Trace < time.Second {
		return fmt.Errorf("trace timeout too low")
	}

	// Validate DNS config
	if c.Global.DNS.DefaultMode != "resolv_conf" && c.Global.DNS.DefaultMode != "explicit" {
		return fmt.Errorf("dns.default_mode must be 'resolv_conf' or 'explicit'")
	}
	if c.Global.DNS.DefaultMode == "explicit" && len(c.Global.DNS.ExplicitResolvers) == 0 {
		return fmt.Errorf("explicit resolvers required when default_mode is 'explicit'")
	}

	// Validate targets
	if len(c.Targets) == 0 {
		return fmt.Errorf("at least one target is required")
	}

	targetNames := make(map[string]bool)
	for i, target := range c.Targets {
		if target.Name == "" {
			return fmt.Errorf("target[%d]: name is required", i)
		}
		if targetNames[target.Name] {
			return fmt.Errorf("target[%d]: duplicate name '%s'", i, target.Name)
		}
		targetNames[target.Name] = true

		if target.Type != "domain" && target.Type != "ip" {
			return fmt.Errorf("target[%d]: type must be 'domain' or 'ip'", i)
		}
		if target.Value == "" {
			return fmt.Errorf("target[%d]: value is required", i)
		}
		if len(target.Ports) == 0 && target.HTTP == nil {
			return fmt.Errorf("target[%d]: must specify ports or http config", i)
		}
		if target.HTTP != nil {
			if target.HTTP.URL == "" {
				return fmt.Errorf("target[%d]: http.url is required", i)
			}
			if len(target.HTTP.ExpectedStatus) == 0 {
				return fmt.Errorf("target[%d]: http.expected_status is required", i)
			}
		}
	}

	return nil
}
