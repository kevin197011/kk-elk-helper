// Copyright (c) 2025 kk
//
// This software is released under the MIT License.
// https://opensource.org/licenses/MIT

package notifier

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/kk/elk-helper/backend/internal/models"
)

// Sender sends alert notifications to an external webhook.
type Sender interface {
	SendAlert(ruleName, indexName string, logs []map[string]interface{}, logCount int, fromTime, toTime time.Time, retryTimes int) error
}

// NewSender builds a Sender for the given channel type and webhook URL.
func NewSender(channelType, webhookURL string) (Sender, error) {
	switch channelType {
	case models.ChannelTypeLark, "":
		return NewLarkClient(webhookURL), nil
	case models.ChannelTypeTeams:
		return NewTeamsClient(webhookURL), nil
	default:
		return nil, fmt.Errorf("unsupported channel type: %s", channelType)
	}
}

func backoffWithJitter(attempt int) time.Duration {
	base := time.Duration(1<<uint(attempt-1)) * time.Second
	if base > 8*time.Second {
		base = 8 * time.Second
	}
	jitter := time.Duration(rand.Intn(250)) * time.Millisecond
	return base + jitter
}
