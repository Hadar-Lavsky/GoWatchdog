package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	// DefaultCheckInterval is the default interval between health check cycles (seconds)
	DefaultCheckInterval = 60
	// DefaultCheckTimeout is the default timeout per HTTP check (seconds)
	DefaultCheckTimeout = 5
	// DefaultMetricsPort is the default port for the Prometheus metrics HTTP server
	DefaultMetricsPort = 8080
)

// Config holds the application configuration loaded from environment variables
type Config struct {
	// ServiceURLs is a comma-separated list of URLs to monitor
	ServiceURLs []string
	// SlackWebhookURL is the Slack incoming webhook URL for alerts
	SlackWebhookURL string
	// CheckIntervalSeconds is how often to run the health check cycle
	CheckIntervalSeconds int
	// CheckTimeoutSeconds is the timeout for each individual HTTP check
	CheckTimeoutSeconds int
	// MetricsPort is the port for the Prometheus /metrics HTTP endpoint (0 to disable)
	MetricsPort int
}

// Load reads configuration from environment variables
// Supported environment variables:
//   - WATCHDOG_SERVICE_URLS: comma-separated list of URLs to monitor (required)
//   - WATCHDOG_SLACK_WEBHOOK_URL: Slack webhook URL for alerts (optional but recommended)
//   - WATCHDOG_CHECK_INTERVAL: interval between checks in seconds (default: 60)
//   - WATCHDOG_CHECK_TIMEOUT: timeout per check in seconds (default: 5)
//   - WATCHDOG_METRICS_PORT: port for /metrics endpoint (default: 8080, 0 to disable)
func Load() (*Config, error) {
	urlsStr := os.Getenv("WATCHDOG_SERVICE_URLS")
	if urlsStr == "" {
		return nil, fmt.Errorf("WATCHDOG_SERVICE_URLS is required but not set")
	}

	urls := parseURLs(urlsStr)
	if len(urls) == 0 {
		return nil, fmt.Errorf("WATCHDOG_SERVICE_URLS must contain at least one valid URL")
	}

	interval := getEnvInt("WATCHDOG_CHECK_INTERVAL", DefaultCheckInterval)
	if interval <= 0 {
		interval = DefaultCheckInterval
	}

	timeout := getEnvInt("WATCHDOG_CHECK_TIMEOUT", DefaultCheckTimeout)
	if timeout <= 0 {
		timeout = DefaultCheckTimeout
	}

	metricsPort := getEnvInt("WATCHDOG_METRICS_PORT", DefaultMetricsPort)
	if metricsPort < 0 {
		metricsPort = 0
	}

	return &Config{
		ServiceURLs:         urls,
		SlackWebhookURL:     os.Getenv("WATCHDOG_SLACK_WEBHOOK_URL"),
		CheckIntervalSeconds: interval,
		CheckTimeoutSeconds:  timeout,
		MetricsPort:         metricsPort,
	}, nil
}

func parseURLs(s string) []string {
	parts := strings.Split(s, ",")
	urls := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			urls = append(urls, trimmed)
		}
	}
	return urls
}

func getEnvInt(key string, defaultVal int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return i
}
