package notifier

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

const (
	defaultHTTPTimeout = 10 * time.Second
)

// SlackNotifier sends alerts to Slack via incoming webhooks
type SlackNotifier struct {
	webhookURL string
	client     *http.Client
}

// NewSlackNotifier creates a new Slack notifier
// If webhookURL is empty, notifications will be logged but not sent
func NewSlackNotifier(webhookURL string) *SlackNotifier {
	return &SlackNotifier{
		webhookURL: webhookURL,
		client: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
	}
}

// AlertPayload represents the Slack message payload
type AlertPayload struct {
	Text string `json:"text"`
}

// Notify sends an alert to Slack
// If the webhook URL is not configured, the message is logged only
func (n *SlackNotifier) Notify(ctx context.Context, serviceURL string, statusCode int, errMsg string) error {
	text := formatAlertMessage(serviceURL, statusCode, errMsg)

	if n.webhookURL == "" {
		slog.Warn("Slack webhook not configured, alert logged only",
			"service", serviceURL,
			"status", statusCode,
			"error", errMsg)
		return nil
	}

	payload := AlertPayload{Text: text}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, n.webhookURL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := n.client.Do(req)
	if err != nil {
		return fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("slack webhook returned status %d", resp.StatusCode)
	}

	slog.Info("Slack alert sent successfully", "service", serviceURL)
	return nil
}

func formatAlertMessage(serviceURL string, statusCode int, errMsg string) string {
	if errMsg != "" {
		return fmt.Sprintf(":rotating_light: *GoWatchdog Alert* - Service *%s* is DOWN\nError: %s", serviceURL, errMsg)
	}
	return fmt.Sprintf(":rotating_light: *GoWatchdog Alert* - Service *%s* returned status %d (expected 200)", serviceURL, statusCode)
}
