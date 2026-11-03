// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package notifier

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// TeamsClient sends Adaptive Card alerts to a Teams webhook.
type TeamsClient struct {
	webhookURL string
	httpClient *http.Client
}

// NewTeamsClient creates a Teams webhook client.
func NewTeamsClient(webhookURL string) *TeamsClient {
	return &TeamsClient{
		webhookURL: webhookURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}
}

// SendAlert posts an Adaptive Card to the Teams webhook. HTTP 2xx is success.
func (tc *TeamsClient) SendAlert(ruleName, indexName string, logs []map[string]interface{}, logCount int, fromTime, toTime time.Time, retryTimes int) error {
	if logCount <= 0 {
		logCount = len(logs)
	}
	if retryTimes < 1 {
		retryTimes = 1
	}

	slog.Info("Sending alert to Teams", "rule_name", ruleName, "index_name", indexName, "log_count", logCount, "retry_times", retryTimes)
	payload := tc.buildMessage(ruleName, indexName, logs, logCount, fromTime, toTime)

	for attempt := 1; attempt <= retryTimes; attempt++ {
		body, err := json.Marshal(payload)
		if err != nil {
			return fmt.Errorf("failed to marshal teams message: %w", err)
		}

		req, err := http.NewRequest("POST", tc.webhookURL, bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("failed to create teams request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")

		resp, err := tc.httpClient.Do(req)
		if err != nil {
			slog.Warn("Teams request failed", "rule_name", ruleName, "attempt", attempt, "error", err)
			if attempt < retryTimes {
				time.Sleep(backoffWithJitter(attempt))
				continue
			}
			return fmt.Errorf("failed to send to Teams after %d attempts: %w", retryTimes, err)
		}

		respBody, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			slog.Info("Alert sent successfully to Teams", "rule_name", ruleName, "attempt", attempt, "status_code", resp.StatusCode)
			return nil
		}

		slog.Warn("Teams webhook non-2xx", "rule_name", ruleName, "attempt", attempt, "status_code", resp.StatusCode, "body", string(respBody))
		if attempt < retryTimes {
			time.Sleep(backoffWithJitter(attempt))
			continue
		}
		return fmt.Errorf("teams webhook error status=%d body=%s", resp.StatusCode, truncate(string(respBody), 200))
	}
	return fmt.Errorf("failed to send to Teams after %d attempts", retryTimes)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func (tc *TeamsClient) buildMessage(ruleName, indexName string, logs []map[string]interface{}, logCount int, fromTime, toTime time.Time) map[string]interface{} {
	facts := []map[string]string{
		{"title": "规则", "value": ruleName},
		{"title": "索引", "value": indexName},
		{"title": "数量", "value": fmt.Sprintf("%d", logCount)},
		{"title": "时间", "value": fmt.Sprintf("%s ~ %s", formatTime(fromTime), formatTime(toTime))},
	}

	body := []map[string]interface{}{
		{
			"type":   "TextBlock",
			"text":   "🚨 ELK Helper 告警",
			"weight": "Bolder",
			"size":   "Medium",
			"wrap":   true,
		},
		{
			"type": "FactSet",
			"facts": facts,
		},
	}

	limit := 3
	if len(logs) < limit {
		limit = len(logs)
	}
	for i := 0; i < limit; i++ {
		body = append(body, map[string]interface{}{
			"type": "TextBlock",
			"text": fmt.Sprintf("**日志 #%d**\n%s", i+1, teamsLogSummary(logs[i])),
			"wrap": true,
		})
	}

	card := map[string]interface{}{
		"type":    "AdaptiveCard",
		"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
		"version": "1.4",
		"body":    body,
	}

	// Teams Incoming Webhook / Workflows accept Adaptive Card wrapped as attachments.
	return map[string]interface{}{
		"type": "message",
		"attachments": []map[string]interface{}{
			{
				"contentType": "application/vnd.microsoft.card.adaptive",
				"contentUrl":  nil,
				"content":     card,
			},
		},
	}
}

func teamsLogSummary(log map[string]interface{}) string {
	parts := []string{}
	add := func(label string, keys ...string) {
		for _, k := range keys {
			if v, ok := log[k]; ok && v != nil {
				s := strings.TrimSpace(fmt.Sprintf("%v", v))
				if s != "" {
					parts = append(parts, fmt.Sprintf("%s: %s", label, s))
					return
				}
			}
		}
	}
	add("time", "@timestamp")
	add("request", "request", "url", "path")
	add("code", "response_code", "status")
	add("module", "module")
	add("node", "node_ip", "host")
	add("msg", "message", "msg")
	if len(parts) == 0 {
		b, _ := json.Marshal(log)
		s := string(b)
		if len(s) > 240 {
			s = s[:240] + "..."
		}
		return s
	}
	return strings.Join(parts, " | ")
}
