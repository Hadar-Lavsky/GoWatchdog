package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gowatchdog/gowatchdog/internal/notifier"
)

// CheckResult holds the result of a single health check
type CheckResult struct {
	URL        string
	StatusCode int
	Err        error
	Healthy    bool
}

// Monitor performs concurrent HTTP health checks on a list of services
type Monitor struct {
	client   *http.Client
	notifier *notifier.SlackNotifier
}

// New creates a new Monitor with the given timeout per check
func New(timeout time.Duration, slackNotifier *notifier.SlackNotifier) *Monitor {
	return &Monitor{
		client: &http.Client{
			Timeout: timeout,
		},
		notifier: slackNotifier,
	}
}

// RunCycle performs a single health check cycle on all URLs concurrently
// It uses goroutines and sync.WaitGroup for concurrency
func (m *Monitor) RunCycle(ctx context.Context, urls []string) []CheckResult {
	var wg sync.WaitGroup
	results := make([]CheckResult, len(urls))

	for i, url := range urls {
		wg.Add(1)
		go func(idx int, targetURL string) {
			defer wg.Done()
			results[idx] = m.checkOne(ctx, targetURL)
		}(i, url)
	}

	wg.Wait()
	return results
}

// checkOne performs a single HTTP GET health check
func (m *Monitor) checkOne(ctx context.Context, url string) CheckResult {
	start := time.Now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		slog.Error("Failed to create request", "url", url, "error", err)
		m.recordMetrics(url, 0, err, start)
		return CheckResult{
			URL:     url,
			Err:     err,
			Healthy: false,
		}
	}

	resp, err := m.client.Do(req)
	if err != nil {
		slog.Error("Health check failed", "url", url, "error", err)
		m.recordMetrics(url, 0, err, start)
		return CheckResult{
			URL:     url,
			Err:     err,
			Healthy: false,
		}
	}
	defer resp.Body.Close()

	healthy := resp.StatusCode == http.StatusOK
	if !healthy {
		slog.Warn("Service returned non-200 status",
			"url", url,
			"status", resp.StatusCode)
	}

	m.recordMetrics(url, resp.StatusCode, nil, start)

	return CheckResult{
		URL:        url,
		StatusCode: resp.StatusCode,
		Err:        nil,
		Healthy:    healthy,
	}
}

func (m *Monitor) recordMetrics(url string, statusCode int, err error, start time.Time) {
	status := statusLabel(statusCode, err)
	checksTotal.WithLabelValues(url, status).Inc()

	up := 0.0
	if err == nil && statusCode == http.StatusOK {
		up = 1.0
	}
	serviceUp.WithLabelValues(url).Set(up)

	checkDuration.WithLabelValues(url).Observe(time.Since(start).Seconds())
}

// ProcessResults sends Slack alerts for any unhealthy services
func (m *Monitor) ProcessResults(ctx context.Context, results []CheckResult) {
	for _, r := range results {
		if r.Healthy {
			slog.Info("Service healthy", "url", r.URL, "status", r.StatusCode)
			continue
		}

		errMsg := ""
		if r.Err != nil {
			errMsg = r.Err.Error()
		} else {
			errMsg = fmt.Sprintf("HTTP %d", r.StatusCode)
		}

		if err := m.notifier.Notify(ctx, r.URL, r.StatusCode, errMsg); err != nil {
			slog.Error("Failed to send Slack alert", "url", r.URL, "error", err)
		}
	}
}
