// Copyright (c) 2026 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package notifier

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/kevin197011/kkelk/internal/models"
)

type clientFactory func(webhookURL string, teams bool) *LarkClient

func newClient(webhookURL string, teams bool) *LarkClient {
	c := NewLarkClient(webhookURL)
	c.teams = teams
	return c
}

// HasTarget reports whether the rule has an enabled channel or a legacy webhook.
func HasTarget(rule *models.Rule) bool {
	for _, ch := range rule.Channels {
		if ch.Enabled && strings.TrimSpace(ch.WebhookURL) != "" {
			return true
		}
	}
	return strings.TrimSpace(rule.LarkWebhook) != ""
}

// Dispatch sends the alert to every enabled bound channel; with no channels bound it
// falls back to the legacy lark_webhook. Nil when at least one send succeeds.
func Dispatch(rule *models.Rule, logs []map[string]interface{}, logCount int, fromTime, toTime time.Time, retryTimes int) error {
	return dispatch(newClient, rule, logs, logCount, fromTime, toTime, retryTimes)
}

func dispatch(client clientFactory, rule *models.Rule, logs []map[string]interface{}, logCount int, fromTime, toTime time.Time, retryTimes int) error {
	var errs []string
	sent := 0
	send := func(label, url string, teams bool) {
		if err := client(url, teams).SendAlert(rule.Name, rule.IndexPattern, logs, logCount, fromTime, toTime, retryTimes); err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", label, err))
			return
		}
		sent++
	}

	for _, ch := range rule.Channels {
		if ch.Enabled && strings.TrimSpace(ch.WebhookURL) != "" {
			send("channel "+ch.Name, ch.WebhookURL, ch.Type == models.ChannelTeams)
		}
	}
	if len(rule.Channels) == 0 && strings.TrimSpace(rule.LarkWebhook) != "" {
		send("lark_webhook", rule.LarkWebhook, false)
	}

	switch {
	case sent == 0 && len(errs) == 0:
		return fmt.Errorf("no notification target configured")
	case sent == 0:
		return fmt.Errorf("all notification sends failed: %s", strings.Join(errs, "; "))
	case len(errs) > 0:
		slog.Warn("Partial notification failure", "rule_id", rule.ID, "sent", sent, "errors", strings.Join(errs, "; "))
	}
	return nil
}
