# GoWatchdog

A production-ready, lightweight monitoring tool that performs concurrent HTTP health checks on microservices and sends Slack alerts when services are down or return non-200 status codes.

## Features

- **Concurrent Health Checks** – Uses goroutines and `sync.WaitGroup` to check all services in parallel
- **Slack Alerting** – Sends alerts via webhooks when a service is down or returns non-200
- **Prometheus Metrics** – Exposes `/metrics` with check counts, service status, and response times
- **Environment-based Config** – Clean configuration via environment variables
- **Context Timeouts** – 5-second timeout per check (configurable)
- **Minimal Docker Image** – Multi-stage build with scratch base for a tiny attack surface
- **Statically Linked Binary** – No runtime dependencies

## Project Structure

```
GoWatchdog/
├── cmd/
│   └── watchdog/
│       └── main.go          # Entry point
├── internal/
│   ├── monitor/             # Health checks and worker pool
│   │   └── monitor.go
│   └── notifier/            # Slack webhook integration
│       └── slack.go
├── pkg/
│   └── config/              # Configuration loading
│       └── config.go
├── Dockerfile
├── go.mod
└── README.md
```

## Configuration

| Variable | Required | Default | Description |
|----------|----------|---------|-------------|
| `WATCHDOG_SERVICE_URLS` | Yes | - | Comma-separated list of URLs to monitor |
| `WATCHDOG_SLACK_WEBHOOK_URL` | No | - | Slack incoming webhook URL for alerts |
| `WATCHDOG_CHECK_INTERVAL` | No | 60 | Interval between check cycles (seconds) |
| `WATCHDOG_CHECK_TIMEOUT` | No | 5 | Timeout per HTTP check (seconds) |
| `WATCHDOG_METRICS_PORT` | No | 8080 | Port for Prometheus `/metrics` endpoint (0 to disable) |

### Example

```bash
export WATCHDOG_SERVICE_URLS="https://api.example.com/health,https://auth.example.com/health"
export WATCHDOG_SLACK_WEBHOOK_URL="https://hooks.slack.com/services/xxx/yyy/zzz"
export WATCHDOG_CHECK_INTERVAL=60
export WATCHDOG_CHECK_TIMEOUT=5
export WATCHDOG_METRICS_PORT=8080
```

If `WATCHDOG_SLACK_WEBHOOK_URL` is not set, alerts are logged but not sent to Slack.

If `WATCHDOG_METRICS_PORT` is 0, the metrics server is disabled.

## Prometheus Metrics

When `WATCHDOG_METRICS_PORT` is set (default 8080), visit `http://localhost:8080/metrics` to view:

| Metric | Type | Labels | Description |
|--------|------|--------|-------------|
| `watchdog_checks_total` | Counter | url, status | Total health check attempts (status: HTTP code or "error") |
| `watchdog_service_up` | Gauge | url | 1 if healthy, 0 if unhealthy |
| `watchdog_check_duration_seconds` | Histogram | url | Response time per check |

## Building

### Local Build

```bash
go build -o watchdog ./cmd/watchdog
```

### Docker Build

```bash
docker build -t gowatchdog:latest .
```

The image uses a multi-stage build:
- **Stage 1** – `golang:alpine` for compiling the binary
- **Stage 2** – `scratch` with only the binary and CA certificates

## Running

### Locally

```bash
./watchdog
```

### Docker

```bash
docker run --rm -p 8080:8080 \
  -e WATCHDOG_SERVICE_URLS="https://httpbin.org/status/200,https://httpbin.org/get" \
  -e WATCHDOG_SLACK_WEBHOOK_URL="https://hooks.slack.com/services/xxx/yyy/zzz" \
  -e WATCHDOG_CHECK_INTERVAL=60 \
  gowatchdog:latest
```

Then visit `http://localhost:8080/metrics` for Prometheus metrics.

### Kubernetes

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: gowatchdog-config
data:
  WATCHDOG_SERVICE_URLS: "https://api/health,https://auth/health"
  WATCHDOG_CHECK_INTERVAL: "60"
---
apiVersion: v1
kind: Secret
metadata:
  name: gowatchdog-secrets
type: Opaque
stringData:
  WATCHDOG_SLACK_WEBHOOK_URL: "https://hooks.slack.com/services/xxx/yyy/zzz"
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gowatchdog
spec:
  replicas: 1
  selector:
    matchLabels:
      app: gowatchdog
  template:
    metadata:
      labels:
        app: gowatchdog
    spec:
      containers:
        - name: watchdog
          image: gowatchdog:latest
          envFrom:
            - configMapRef:
                name: gowatchdog-config
            - secretRef:
                name: gowatchdog-secrets
```

## Slack Webhook Setup

1. In Slack, go to **Apps** → **Incoming Webhooks** → **Add to Slack**
2. Choose a channel for alerts
3. Copy the webhook URL and set it as `WATCHDOG_SLACK_WEBHOOK_URL`

## Logging

GoWatchdog uses `slog` with JSON output. Example:

```json
{"time":"2025-02-22T10:00:00Z","level":"INFO","msg":"Service healthy","url":"https://api/health","status":200}
{"time":"2025-02-22T10:00:05Z","level":"WARN","msg":"Service returned non-200 status","url":"https://auth/health","status":503}
```

## Graceful Shutdown

The process handles `SIGINT` and `SIGTERM` for clean shutdown.

## License

MIT
