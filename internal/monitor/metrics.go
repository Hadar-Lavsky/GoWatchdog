package monitor

import (
	"log/slog"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	checksTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "watchdog_checks_total",
			Help: "Total number of health check attempts",
		},
		[]string{"url", "status"},
	)

	serviceUp = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "watchdog_service_up",
			Help: "Whether the service is up (1) or down (0)",
		},
		[]string{"url"},
	)

	checkDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "watchdog_check_duration_seconds",
			Help:    "Health check response time in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"url"},
	)
)

func init() {
	if err := prometheus.Register(checksTotal); err != nil {
		slog.Error("Failed to register watchdog_checks_total", "error", err)
	}
	if err := prometheus.Register(serviceUp); err != nil {
		slog.Error("Failed to register watchdog_service_up", "error", err)
	}
	if err := prometheus.Register(checkDuration); err != nil {
		slog.Error("Failed to register watchdog_check_duration_seconds", "error", err)
	}
}

func statusLabel(statusCode int, err error) string {
	if err != nil {
		return "error"
	}
	return strconv.Itoa(statusCode)
}
