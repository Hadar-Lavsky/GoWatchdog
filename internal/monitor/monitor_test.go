package monitor

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gowatchdog/gowatchdog/internal/notifier"
)

func init() {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError})))
}

func TestRunCycle_HealthyAndUnhealthy(t *testing.T) {
	healthyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer healthyServer.Close()

	unhealthyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer unhealthyServer.Close()

	notifier := notifier.NewSlackNotifier("")
	m := New(5*time.Second, notifier)

	ctx := context.Background()
	urls := []string{healthyServer.URL, unhealthyServer.URL}

	results := m.RunCycle(ctx, urls)

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	healthyResult := results[0]
	if healthyResult.URL != healthyServer.URL {
		t.Errorf("healthy result URL: got %q, want %q", healthyResult.URL, healthyServer.URL)
	}
	if !healthyResult.Healthy {
		t.Errorf("healthy result: expected Healthy=true, got false (status=%d, err=%v)", healthyResult.StatusCode, healthyResult.Err)
	}
	if healthyResult.StatusCode != http.StatusOK {
		t.Errorf("healthy result status: got %d, want 200", healthyResult.StatusCode)
	}
	if healthyResult.Err != nil {
		t.Errorf("healthy result: expected no error, got %v", healthyResult.Err)
	}

	unhealthyResult := results[1]
	if unhealthyResult.URL != unhealthyServer.URL {
		t.Errorf("unhealthy result URL: got %q, want %q", unhealthyResult.URL, unhealthyServer.URL)
	}
	if unhealthyResult.Healthy {
		t.Errorf("unhealthy result: expected Healthy=false, got true")
	}
	if unhealthyResult.StatusCode != http.StatusNotFound {
		t.Errorf("unhealthy result status: got %d, want 404", unhealthyResult.StatusCode)
	}
	if unhealthyResult.Err != nil {
		t.Errorf("unhealthy result: expected no error for HTTP 404, got %v", unhealthyResult.Err)
	}
}

func TestRunCycle_ContextTimeout(t *testing.T) {
	slowServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(http.StatusOK)
	}))
	defer slowServer.Close()

	notifier := notifier.NewSlackNotifier("")
	m := New(30*time.Second, notifier)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	urls := []string{slowServer.URL}
	results := m.RunCycle(ctx, urls)

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	r := results[0]
	if r.Healthy {
		t.Errorf("expected Healthy=false on context timeout, got true")
	}
	if r.Err == nil {
		t.Fatalf("expected context.DeadlineExceeded or similar error, got nil")
	}
	if r.URL != slowServer.URL {
		t.Errorf("result URL: got %q, want %q", r.URL, slowServer.URL)
	}
}

func TestRunCycle_EmptyURLs(t *testing.T) {
	notifier := notifier.NewSlackNotifier("")
	m := New(5*time.Second, notifier)

	ctx := context.Background()
	results := m.RunCycle(ctx, []string{})

	if len(results) != 0 {
		t.Errorf("expected 0 results for empty urls, got %d", len(results))
	}
}

func TestRunCycle_ConcurrentCalls(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	notifier := notifier.NewSlackNotifier("")
	m := New(5*time.Second, notifier)
	urls := []string{server.URL}
	ctx := context.Background()

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results := m.RunCycle(ctx, urls)
			if len(results) != 1 || !results[0].Healthy {
				t.Error("concurrent RunCycle: unexpected result")
			}
		}()
	}
	wg.Wait()
}

func TestProcessResults_DoesNotPanic(t *testing.T) {
	slackNotifier := notifier.NewSlackNotifier("")
	m := New(5*time.Second, slackNotifier)

	ctx := context.Background()
	results := []CheckResult{
		{URL: "http://healthy.local", StatusCode: 200, Healthy: true},
		{URL: "http://unhealthy.local", StatusCode: 503, Healthy: false},
		{URL: "http://error.local", Err: context.DeadlineExceeded, Healthy: false},
	}

	m.ProcessResults(ctx, results)
}
