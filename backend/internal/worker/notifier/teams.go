// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package notifier

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// IsTeamsWebhook reports Power Automate / Workflows or legacy Office Incoming Webhook URLs.
func IsTeamsWebhook(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	path := strings.ToLower(u.Path)
	switch {
	case strings.HasSuffix(host, "logic.azure.com"):
		return true
	case strings.Contains(host, "api.powerplatform.com"):
		return true
	case strings.Contains(host, "powerautomate.com"):
		return true
	case strings.Contains(host, "webhook.office.com"):
		return true
	case strings.Contains(host, "outlook.office.com") && strings.Contains(path, "webhook"):
		return true
	case strings.Contains(path, "/workflows/") && strings.Contains(path, "/triggers/"):
		return true
	default:
		return false
	}
}

func isTeamsWorkflowsURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	path := strings.ToLower(u.Path)
	switch {
	case strings.HasSuffix(host, "logic.azure.com"):
		return true
	case strings.Contains(host, "api.powerplatform.com"):
		return true
	case strings.Contains(host, "powerautomate.com"):
		return true
	case strings.Contains(path, "/workflows/") && strings.Contains(path, "/triggers/"):
		return true
	default:
		return false
	}
}

func buildTeamsAlertPayload(ruleName, indexName string, logs []map[string]interface{}, logCount int, fromTime, toTime time.Time, webhookURL string) map[string]interface{} {
	if logCount <= 0 {
		logCount = len(logs)
	}
	title := fmt.Sprintf("KKELK 告警：%s", ruleName)
	var b strings.Builder
	fmt.Fprintf(&b, "索引：%s\n命中：%d 条\n时间：%s ~ %s\n", indexName, logCount, formatTime(fromTime), formatTime(toTime))
	limit := 3
	if len(logs) < limit {
		limit = len(logs)
	}
	for i := 0; i < limit; i++ {
		msg := teamsLogPreview(logs[i])
		if msg == "" {
			continue
		}
		fmt.Fprintf(&b, "\n[%d] %s", i+1, msg)
	}
	body := strings.TrimSpace(b.String())

	if isTeamsWorkflowsURL(webhookURL) {
		card := map[string]interface{}{
			"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
			"type":    "AdaptiveCard",
			"version": "1.4",
			"body": []interface{}{
				map[string]interface{}{
					"type":   "TextBlock",
					"text":   title,
					"weight": "Bolder",
					"size":   "Medium",
					"wrap":   true,
				},
				map[string]interface{}{
					"type": "TextBlock",
					"text": body,
					"wrap": true,
				},
			},
			"fallbackText": title,
		}
		return map[string]interface{}{
			"type": "message",
			"attachments": []interface{}{
				map[string]interface{}{
					"contentType": "application/vnd.microsoft.card.adaptive",
					"contentUrl":  nil,
					"content":     card,
				},
			},
		}
	}

	// Legacy Office 365 Incoming Webhook MessageCard.
	return map[string]interface{}{
		"@type":      "MessageCard",
		"@context":   "http://schema.org/extensions",
		"themeColor": "E74C3C",
		"summary":    title,
		"sections": []interface{}{
			map[string]interface{}{
				"activityTitle": title,
				"text":          body,
			},
		},
	}
}

// BuildTeamsTestPayload builds a Teams test message (Workflows Adaptive Card or MessageCard).
func BuildTeamsTestPayload(webhookURL string) map[string]interface{} {
	title := "KKELK 连接测试"
	body := "测试消息：KKELK Teams Webhook 连接成功"
	if isTeamsWorkflowsURL(webhookURL) {
		card := map[string]interface{}{
			"$schema": "http://adaptivecards.io/schemas/adaptive-card.json",
			"type":    "AdaptiveCard",
			"version": "1.4",
			"body": []interface{}{
				map[string]interface{}{"type": "TextBlock", "text": title, "weight": "Bolder", "wrap": true},
				map[string]interface{}{"type": "TextBlock", "text": body, "wrap": true},
			},
			"fallbackText": title,
		}
		return map[string]interface{}{
			"type": "message",
			"attachments": []interface{}{
				map[string]interface{}{
					"contentType": "application/vnd.microsoft.card.adaptive",
					"contentUrl":  nil,
					"content":     card,
				},
			},
		}
	}
	return map[string]interface{}{
		"@type":      "MessageCard",
		"@context":   "http://schema.org/extensions",
		"themeColor": "3498DB",
		"summary":    title,
		"sections": []interface{}{
			map[string]interface{}{"activityTitle": title, "text": body},
		},
	}
}

func teamsLogPreview(log map[string]interface{}) string {
	for _, key := range []string{"message", "msg", "log", "error.message", "ERROR_MESSAGE"} {
		if v, ok := log[key]; ok {
			s := strings.TrimSpace(fmt.Sprint(v))
			if s != "" && s != "<nil>" {
				if len(s) > 200 {
					return s[:200] + "…"
				}
				return s
			}
		}
	}
	return ""
}
