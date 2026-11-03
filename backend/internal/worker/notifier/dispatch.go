// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package notifier

import (
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/kk/elk-helper/backend/internal/models"
)

// HasNotificationTarget reports whether the rule has any channel or legacy webhook.
func HasNotificationTarget(rule *models.Rule) bool {
	if rule == nil {
		return false
	}
	for _, ch := range rule.Channels {
		if ch.Enabled && strings.TrimSpace(ch.WebhookURL) != "" {
			return true
		}
	}
	return strings.TrimSpace(rule.LarkWebhook) != ""
}

// DispatchAlert sends the alert to all enabled bound channels; falls back to legacy Lark webhook.
// Returns nil if at least one send succeeds (or there were no targets — caller should check HasNotificationTarget).
func DispatchAlert(rule *models.Rule, logs []map[string]interface{}, logCount int, fromTime, toTime time.Time, retryTimes int) error {
	var errs []string
	sent := 0

	for _, ch := range rule.Channels {
		if !ch.Enabled || strings.TrimSpace(ch.WebhookURL) == "" {
			continue
		}
		sender, err := NewSender(ch.Type, ch.WebhookURL)
		if err != nil {
			errs = append(errs, fmt.Sprintf("channel %s: %v", ch.Name, err))
			continue
		}
		slog.Info("Dispatching alert to channel", "rule_id", rule.ID, "channel_id", ch.ID, "channel_name", ch.Name, "channel_type", ch.Type)
		if err := sender.SendAlert(rule.Name, rule.IndexPattern, logs, logCount, fromTime, toTime, retryTimes); err != nil {
			errs = append(errs, fmt.Sprintf("channel %s (%s): %v", ch.Name, ch.Type, err))
			continue
		}
		sent++
	}

	if sent == 0 && strings.TrimSpace(rule.LarkWebhook) != "" && len(rule.Channels) == 0 {
		slog.Info("Dispatching alert via legacy lark_webhook", "rule_id", rule.ID)
		client := NewLarkClient(rule.LarkWebhook)
		if err := client.SendAlert(rule.Name, rule.IndexPattern, logs, logCount, fromTime, toTime, retryTimes); err != nil {
			errs = append(errs, fmt.Sprintf("legacy lark_webhook: %v", err))
		} else {
			sent++
		}
	}

	if sent == 0 {
		if len(errs) == 0 {
			return fmt.Errorf("no notification target configured")
		}
		return fmt.Errorf("all notification sends failed: %s", strings.Join(errs, "; "))
	}
	if len(errs) > 0 {
		slog.Warn("Partial notification failure", "rule_id", rule.ID, "sent", sent, "errors", strings.Join(errs, "; "))
	}
	return nil
}
